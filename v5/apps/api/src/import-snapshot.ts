import { createHash, randomUUID } from "node:crypto";
import type { IncomingHttpHeaders } from "node:http";
import { inflateRawSync } from "node:zlib";
import type { FastifyInstance, FastifyReply } from "fastify";
import ExcelJS from "exceljs";
import postgres from "postgres";
import {
  materializeSourceSkuEvidence,
  type SourceSkuMappingProfile,
  type SourceSkuMaterialization,
} from "./source-sku-materialization.js";

type ImportSqlClient = ReturnType<typeof postgres>;

export type PilotAuthority = Readonly<{
  actorId: string;
  storeId: string;
  outletId: string;
  capabilities: readonly string[];
}>;

export type PilotAuthorityProvider = () =>
  | PilotAuthority
  | null
  | Promise<PilotAuthority | null>;

export function pilotAuthorityProviderFromEnvironment(
  env: Readonly<Record<string, string | undefined>> = process.env,
): PilotAuthorityProvider {
  const actorId = env.ZAPNA_V5_PILOT_ACTOR_ID?.trim() ?? "";
  const storeId = env.ZAPNA_V5_PILOT_STORE_ID?.trim() ?? "";
  const outletId = env.ZAPNA_V5_PILOT_OUTLET_ID?.trim() ?? "";
  const rawCapabilities = env.ZAPNA_V5_PILOT_CAPABILITIES?.trim() ?? "";
  const capabilities = rawCapabilities
    .split(",")
    .map((value) => value.trim())
    .filter(Boolean);
  const uniqueCapabilities = [...new Set(capabilities)];
  const authority = actorId && storeId && outletId &&
      rawCapabilities &&
      uniqueCapabilities.length === capabilities.length &&
      uniqueCapabilities.every(validCapabilityToken)
    ? {
        actorId,
        storeId,
        outletId,
        capabilities: uniqueCapabilities,
      } satisfies PilotAuthority
    : null;
  return async () => authority;
}

export function operatorWebOriginFromEnvironment(
  env: Readonly<Record<string, string | undefined>> = process.env,
): string | null {
  const raw = env.ZAPNA_V5_OPERATOR_WEB_ORIGIN?.trim();
  if (!raw) return null;
  try {
    const parsed = new URL(raw);
    if (
      parsed.username ||
      parsed.password ||
      parsed.pathname !== "/" ||
      parsed.search ||
      parsed.hash ||
      parsed.origin === "null"
    ) return null;
    const localHttp = parsed.protocol === "http:" &&
      (parsed.hostname === "127.0.0.1" || parsed.hostname === "localhost") &&
      parsed.port !== "";
    if (parsed.protocol !== "https:" && !localHttp) return null;
    return parsed.origin;
  } catch {
    return null;
  }
}

export type ImportSnapshotState =
  | "awaiting_table_selection"
  | "ready_for_mapping";

export type DetectedTable = Readonly<{
  sheetName: string;
  suggestedHeaderRowNumber: number;
  headers: readonly string[];
  detectedRowCount: number;
}>;

export type ImportSnapshotDetection = Readonly<{
  tables: readonly DetectedTable[];
  suggestedSheetName: string | null;
  ambiguous: boolean;
}>;

export type ImportSnapshotSummary = Readonly<{
  snapshotId: string;
  version: number;
  state: ImportSnapshotState;
  scope: Readonly<{
    storeId: string;
    outletId: string;
  }>;
  file: Readonly<{
    name: string;
    contentType: string;
    sizeBytes: number;
    sha256: string;
  }>;
  detection: ImportSnapshotDetection;
  selection?: ImportSnapshotSelection;
}>;

export type ImportSnapshotSelection = Readonly<{
  sheetName: string;
  headerRowNumber: number;
  headers: readonly string[];
  sourceShapeHash: string;
  counts: Readonly<{
    detected: number;
    parseValid: number;
    parserError: number;
  }>;
}>;

export type ImportSnapshotTablePreview = Readonly<{
  sheetName: string;
  headerRowNumber: number;
  headers: readonly string[];
  detectedRowCount: number;
}>;

export type SourceEvidenceIssue = Readonly<{
  code: string;
  message: string;
}>;

export type SourceEvidenceRow = Readonly<{
  sourceRowNumber: number;
  values: readonly string[];
  rowHash: string;
  issues: readonly SourceEvidenceIssue[];
}>;

export type ImportMappingInput = Readonly<{
  snapshotId: string;
  version: number;
  sourceShape: Readonly<{
    sheetName: string;
    headerRowNumber: number;
    headers: readonly string[];
    sourceShapeHash: string;
  }>;
  sampleRows: readonly Readonly<{
    sourceRowNumber: number;
    values: readonly string[];
  }>[];
}>;

type SubmitImportInput = Readonly<{
  authority: PilotAuthority;
  fileName: string;
  contentType: string;
  idempotencyKey: string;
  bytes: Buffer;
}>;

export type ImportModule = Readonly<{
  submit(input: SubmitImportInput): Promise<ImportSnapshotSummary>;
  readCurrent(input: ReadImportInput): Promise<ImportSnapshotSummary | null>;
  read(input: ReadSnapshotInput): Promise<ImportSnapshotSummary | null>;
  previewTable(input: SelectTableInput): Promise<ImportSnapshotTablePreview>;
  selectTable(input: SelectTableInput): Promise<ImportSnapshotSummary>;
  readMappingInput(input: MappingInputRequest): Promise<ImportMappingInput>;
  materializeSourceSkus(input: SourceSkuMaterializationRequest): Promise<SourceSkuMaterialization>;
  close(): Promise<void>;
}>;

type ReadImportInput = Readonly<{
  authority: PilotAuthority;
}>;

type ReadSnapshotInput = ReadImportInput & Readonly<{
  snapshotId: string;
}>;

type SelectTableInput = ReadSnapshotInput & Readonly<{
  expectedVersion: number;
  sheetName: string;
  headerRowNumber: number;
}>;

type MappingInputRequest = ReadSnapshotInput & Readonly<{
  expectedVersion: number;
  maxRows: number;
}>;

type SourceSkuMaterializationRequest = ReadSnapshotInput & Readonly<{
  expectedVersion: number;
  mappingProfile: SourceSkuMappingProfile;
}>;

type EvidenceReadRequest = ReadSnapshotInput & Readonly<{
  expectedVersion: number;
}>;

type ImportModuleTestHarness = ImportModule & Readonly<{
  scanSourceEvidence(input: EvidenceReadRequest): AsyncIterable<SourceEvidenceRow>;
}>;

function publicImportModule(
  implementation: ImportModuleTestHarness,
): ImportModule {
  return {
    submit: implementation.submit,
    readCurrent: implementation.readCurrent,
    read: implementation.read,
    previewTable: implementation.previewTable,
    selectTable: implementation.selectTable,
    readMappingInput: implementation.readMappingInput,
    materializeSourceSkus: implementation.materializeSourceSkus,
    close: implementation.close,
  };
}

type StoredSnapshot = {
  summary: ImportSnapshotSummary;
  bytes: Buffer;
  actorId: string;
  evidence: readonly SourceEvidenceRow[];
};

export function createMemoryImportModule(): ImportModule {
  return publicImportModule(createMemoryImportModuleImplementation());
}

/** @internal Test-only evidence inspection; never re-export from the production app seam. */
export function createMemoryImportModuleForTest(): ImportModuleTestHarness {
  return createMemoryImportModuleImplementation();
}

function createMemoryImportModuleImplementation(): ImportModuleTestHarness {
  const snapshots = new Map<string, StoredSnapshot>();
  const idempotency = new Map<string, string>();
  const currentByAuthority = new Map<string, string>();

  return {
    async submit(input) {
      const sha256 = fileSha256(input.bytes);
      const idempotencyScope = [
        input.authority.actorId,
        input.authority.storeId,
        input.authority.outletId,
        input.idempotencyKey,
      ].join("\u0000");
      const existingId = idempotency.get(idempotencyScope);
      if (existingId) {
        const existing = snapshots.get(existingId);
        if (
          existing &&
          sameUploadIdentity(
            existing.summary,
            input.fileName,
            input.contentType,
            sha256,
          )
        ) return existing.summary;
        throw new ImportModuleConflict(
          "import_snapshot.idempotency_conflict",
          "This upload key was already used for a different inventory file.",
        );
      }

      const detection = await detectTables(input.contentType, input.bytes);
      const snapshotId = randomUUID();
      const summary: ImportSnapshotSummary = {
        snapshotId,
        version: 1,
        state: "awaiting_table_selection",
        scope: {
          storeId: input.authority.storeId,
          outletId: input.authority.outletId,
        },
        file: {
          name: input.fileName,
          contentType: canonicalContentType(input.contentType),
          sizeBytes: input.bytes.length,
          sha256,
        },
        detection,
      };
      snapshots.set(snapshotId, {
        summary,
        bytes: Buffer.from(input.bytes),
        actorId: input.authority.actorId,
        evidence: [],
      });
      idempotency.set(idempotencyScope, snapshotId);
      currentByAuthority.set(authorityKey(input.authority), snapshotId);
      return summary;
    },
    async readCurrent(input) {
      const snapshotId = currentByAuthority.get(authorityKey(input.authority));
      if (!snapshotId) return null;
      return readAuthorizedSnapshot(snapshots, input.authority, snapshotId)?.summary ?? null;
    },
    async read(input) {
      return readAuthorizedSnapshot(snapshots, input.authority, input.snapshotId)?.summary ?? null;
    },
    async previewTable(input) {
      const stored = readAuthorizedSnapshot(snapshots, input.authority, input.snapshotId);
      if (!stored) throw new ImportModuleNotFound();
      requireSnapshotVersion(stored.summary, input.expectedVersion);
      return prepareTablePreview(
        stored.summary,
        stored.bytes,
        input.sheetName,
        input.headerRowNumber,
      );
    },
    async selectTable(input) {
      const stored = readAuthorizedSnapshot(snapshots, input.authority, input.snapshotId);
      if (!stored) throw new ImportModuleNotFound();
      if (!Number.isSafeInteger(input.expectedVersion) || input.expectedVersion < 1) {
        throw new InvalidImportSelection(
          "import_snapshot.invalid_expected_version",
          "Use the server-issued Import Snapshot version.",
        );
      }
      if (stored.summary.state === "ready_for_mapping") {
        if (
          (
            stored.summary.version === input.expectedVersion ||
            stored.summary.version === input.expectedVersion + 1
          ) &&
          stored.summary.selection?.sheetName === input.sheetName &&
          stored.summary.selection.headerRowNumber === input.headerRowNumber
        ) return stored.summary;
        throw new ImportModuleConflict(
          "import_snapshot.selection_immutable",
          "The selected source table is immutable for this Import Snapshot.",
        );
      }
      if (stored.summary.version !== input.expectedVersion) {
        throw new ImportModuleConflict(
          "import_snapshot.version_conflict",
          "The Import Snapshot changed. Refresh before selecting the table.",
        );
      }
      const prepared = await prepareTableSelection(
        stored.summary,
        stored.bytes,
        input.sheetName,
        input.headerRowNumber,
      );
      stored.evidence = prepared.evidence;
      stored.summary = prepared.summary;
      return stored.summary;
    },
    async readMappingInput(input) {
      const stored = readAuthorizedSnapshot(snapshots, input.authority, input.snapshotId);
      if (!stored) throw new ImportModuleNotFound();
      requireSnapshotVersion(stored.summary, input.expectedVersion);
      return mappingInputFromEvidence(stored.summary, stored.evidence, input.maxRows);
    },
    async materializeSourceSkus(input) {
      const stored = readAuthorizedSnapshot(snapshots, input.authority, input.snapshotId);
      if (!stored) throw new ImportModuleNotFound();
      const selection = requireSourceSkuMaterializationProfile(
        stored.summary,
        input.expectedVersion,
        input.mappingProfile,
      );
      return materializeSourceSkuEvidence(
        input.mappingProfile,
        selection,
        stored.evidence,
      );
    },
    async *scanSourceEvidence(input) {
      const stored = readAuthorizedSnapshot(snapshots, input.authority, input.snapshotId);
      if (!stored) throw new ImportModuleNotFound();
      requireSnapshotVersion(stored.summary, input.expectedVersion);
      for (const row of stored.evidence) yield row;
    },
    async close() {
      snapshots.clear();
      idempotency.clear();
      currentByAuthority.clear();
    },
  };
}

export function createPostgresImportModule(
  connectionString = process.env.ZAPNA_V5_DATABASE_URL ?? process.env.DATABASE_URL,
): ImportModule {
  return publicImportModule(createPostgresImportModuleImplementation(connectionString));
}

/** @internal Test-only evidence inspection; never re-export from the production app seam. */
export function createPostgresImportModuleForTest(
  connectionString = process.env.ZAPNA_V5_DATABASE_URL ?? process.env.DATABASE_URL,
): ImportModuleTestHarness {
  return createPostgresImportModuleImplementation(connectionString);
}

function createPostgresImportModuleImplementation(
  connectionString: string | undefined,
): ImportModuleTestHarness {
  let sql: ImportSqlClient | null = null;
  let schemaReady: Promise<void> | null = null;

  const client = (): ImportSqlClient => {
    if (!connectionString?.trim()) {
      throw new Error(
        "ZAPNA_V5_DATABASE_URL or DATABASE_URL is required for durable v5 import persistence",
      );
    }
    sql ??= postgres(connectionString, { max: 5 });
    return sql;
  };

  const ensureSchema = async (): Promise<ImportSqlClient> => {
    const db = client();
    schemaReady ??= db.begin(async (tx) => {
      await tx`SELECT pg_advisory_xact_lock(90421, 5004)`;
      await tx`
        CREATE TABLE IF NOT EXISTS zapna_v5_import_snapshots (
          snapshot_id text PRIMARY KEY,
          actor_id text NOT NULL,
          store_id text NOT NULL,
          outlet_id text NOT NULL,
          idempotency_key text NOT NULL,
          snapshot_json jsonb NOT NULL,
          source_file_bytes bytea NOT NULL,
          created_sequence bigserial UNIQUE NOT NULL,
          created_at timestamptz NOT NULL DEFAULT now(),
          updated_at timestamptz NOT NULL DEFAULT now(),
          UNIQUE (actor_id, store_id, outlet_id, idempotency_key)
        )
      `;
      await tx`
        CREATE TABLE IF NOT EXISTS zapna_v5_import_source_evidence (
          snapshot_id text NOT NULL
            REFERENCES zapna_v5_import_snapshots(snapshot_id)
            ON DELETE CASCADE,
          source_row_number integer NOT NULL CHECK (source_row_number > 0),
          values_text text[] NOT NULL,
          row_hash text NOT NULL,
          issues_json jsonb NOT NULL,
          PRIMARY KEY (snapshot_id, source_row_number)
        )
      `;
      await tx`
        CREATE INDEX IF NOT EXISTS zapna_v5_import_source_evidence_scan
        ON zapna_v5_import_source_evidence (snapshot_id, source_row_number)
      `;
      await tx`
        CREATE INDEX IF NOT EXISTS zapna_v5_import_snapshots_current_scope
        ON zapna_v5_import_snapshots (
          actor_id,
          store_id,
          outlet_id,
          created_sequence DESC
        )
      `;
    }).then(() => undefined);
    await schemaReady;
    return db;
  };

  return {
    async submit(input) {
      const db = await ensureSchema();
      const sha256 = fileSha256(input.bytes);
      const existing = await db<readonly { snapshot_json: unknown }[]>`
        SELECT snapshot_json
        FROM zapna_v5_import_snapshots
        WHERE actor_id = ${input.authority.actorId}
          AND store_id = ${input.authority.storeId}
          AND outlet_id = ${input.authority.outletId}
          AND idempotency_key = ${input.idempotencyKey}
        LIMIT 1
      `;
      const existingSummary = decodeSnapshotSummary(existing[0]?.snapshot_json);
      if (existingSummary) {
        if (sameUploadIdentity(existingSummary, input.fileName, input.contentType, sha256)) {
          return existingSummary;
        }
        throw new ImportModuleConflict(
          "import_snapshot.idempotency_conflict",
          "This upload key was already used for a different inventory file.",
        );
      }

      const detection = await detectTables(input.contentType, input.bytes);
      const snapshotId = randomUUID();
      const summary: ImportSnapshotSummary = {
        snapshotId,
        version: 1,
        state: "awaiting_table_selection",
        scope: {
          storeId: input.authority.storeId,
          outletId: input.authority.outletId,
        },
        file: {
          name: input.fileName,
          contentType: canonicalContentType(input.contentType),
          sizeBytes: input.bytes.length,
          sha256,
        },
        detection,
      };

      const inserted = await db<readonly { snapshot_json: unknown }[]>`
        INSERT INTO zapna_v5_import_snapshots (
          snapshot_id,
          actor_id,
          store_id,
          outlet_id,
          idempotency_key,
          snapshot_json,
          source_file_bytes
        ) VALUES (
          ${snapshotId},
          ${input.authority.actorId},
          ${input.authority.storeId},
          ${input.authority.outletId},
          ${input.idempotencyKey},
          ${db.json(summary as never)},
          ${input.bytes}
        )
        ON CONFLICT (actor_id, store_id, outlet_id, idempotency_key)
        DO NOTHING
        RETURNING snapshot_json
      `;
      if (inserted.length > 0) return summary;

      const raced = await db<readonly { snapshot_json: unknown }[]>`
        SELECT snapshot_json
        FROM zapna_v5_import_snapshots
        WHERE actor_id = ${input.authority.actorId}
          AND store_id = ${input.authority.storeId}
          AND outlet_id = ${input.authority.outletId}
          AND idempotency_key = ${input.idempotencyKey}
        LIMIT 1
      `;
      const racedSummary = decodeSnapshotSummary(raced[0]?.snapshot_json);
      if (
        racedSummary &&
        sameUploadIdentity(racedSummary, input.fileName, input.contentType, sha256)
      ) {
        return racedSummary;
      }
      throw new ImportModuleConflict(
        "import_snapshot.idempotency_conflict",
        "This upload key was already used for a different inventory file.",
      );
    },
    async readCurrent(input) {
      const db = await ensureSchema();
      const rows = await db<readonly { snapshot_json: unknown }[]>`
        SELECT snapshot_json
        FROM zapna_v5_import_snapshots
        WHERE actor_id = ${input.authority.actorId}
          AND store_id = ${input.authority.storeId}
          AND outlet_id = ${input.authority.outletId}
        ORDER BY created_sequence DESC
        LIMIT 1
      `;
      return decodeSnapshotSummary(rows[0]?.snapshot_json);
    },
    async read(input) {
      const db = await ensureSchema();
      const rows = await db<readonly { snapshot_json: unknown }[]>`
        SELECT snapshot_json
        FROM zapna_v5_import_snapshots
        WHERE snapshot_id = ${input.snapshotId}
          AND actor_id = ${input.authority.actorId}
          AND store_id = ${input.authority.storeId}
          AND outlet_id = ${input.authority.outletId}
        LIMIT 1
      `;
      return decodeSnapshotSummary(rows[0]?.snapshot_json);
    },
    async previewTable(input) {
      const db = await ensureSchema();
      const rows = await db<readonly {
        snapshot_json: unknown;
        source_file_bytes: Buffer | Uint8Array;
      }[]>`
        SELECT snapshot_json, source_file_bytes
        FROM zapna_v5_import_snapshots
        WHERE snapshot_id = ${input.snapshotId}
          AND actor_id = ${input.authority.actorId}
          AND store_id = ${input.authority.storeId}
          AND outlet_id = ${input.authority.outletId}
        LIMIT 1
      `;
      const current = decodeSnapshotSummary(rows[0]?.snapshot_json);
      if (!current || !rows[0]) throw new ImportModuleNotFound();
      requireSnapshotVersion(current, input.expectedVersion);
      return prepareTablePreview(
        current,
        Buffer.from(rows[0].source_file_bytes),
        input.sheetName,
        input.headerRowNumber,
      );
    },
    async selectTable(input) {
      const db = await ensureSchema();
      return db.begin(async (tx) => {
        const rows = await tx<readonly {
          snapshot_json: unknown;
          source_file_bytes: Buffer | Uint8Array;
        }[]>`
          SELECT snapshot_json, source_file_bytes
          FROM zapna_v5_import_snapshots
          WHERE snapshot_id = ${input.snapshotId}
            AND actor_id = ${input.authority.actorId}
            AND store_id = ${input.authority.storeId}
            AND outlet_id = ${input.authority.outletId}
          FOR UPDATE
        `;
        const current = decodeSnapshotSummary(rows[0]?.snapshot_json);
        if (!current || !rows[0]) throw new ImportModuleNotFound();
        if (!Number.isSafeInteger(input.expectedVersion) || input.expectedVersion < 1) {
          throw new InvalidImportSelection(
            "import_snapshot.invalid_expected_version",
            "Use the server-issued Import Snapshot version.",
          );
        }
        if (current.state === "ready_for_mapping") {
          if (
            (
              current.version === input.expectedVersion ||
              current.version === input.expectedVersion + 1
            ) &&
            current.selection?.sheetName === input.sheetName &&
            current.selection.headerRowNumber === input.headerRowNumber
          ) return current;
          throw new ImportModuleConflict(
            "import_snapshot.selection_immutable",
            "The selected source table is immutable for this Import Snapshot.",
          );
        }
        if (current.version !== input.expectedVersion) {
          throw new ImportModuleConflict(
            "import_snapshot.version_conflict",
            "The Import Snapshot changed. Refresh before selecting the table.",
          );
        }
        const prepared = await prepareTableSelection(
          current,
          Buffer.from(rows[0].source_file_bytes),
          input.sheetName,
          input.headerRowNumber,
        );
        if (prepared.evidence.length > 0) {
          for (let offset = 0; offset < prepared.evidence.length; offset += EVIDENCE_WRITE_BATCH_SIZE) {
            const evidenceRows = prepared.evidence
              .slice(offset, offset + EVIDENCE_WRITE_BATCH_SIZE)
              .map((row) => ({
                snapshot_id: input.snapshotId,
                source_row_number: row.sourceRowNumber,
                values_text: [...row.values],
                row_hash: row.rowHash,
                issues_json: tx.json(row.issues as never),
              }));
            await tx`
              INSERT INTO zapna_v5_import_source_evidence
                ${tx(
                  evidenceRows,
                  "snapshot_id",
                  "source_row_number",
                  "values_text",
                  "row_hash",
                  "issues_json",
                )}
            `;
          }
        }
        await tx`
          UPDATE zapna_v5_import_snapshots
          SET snapshot_json = ${tx.json(prepared.summary as never)},
              updated_at = now()
          WHERE snapshot_id = ${input.snapshotId}
        `;
        return prepared.summary;
      });
    },
    async readMappingInput(input) {
      const db = await ensureSchema();
      const snapshotRows = await db<readonly { snapshot_json: unknown }[]>`
        SELECT snapshot_json
        FROM zapna_v5_import_snapshots
        WHERE snapshot_id = ${input.snapshotId}
          AND actor_id = ${input.authority.actorId}
          AND store_id = ${input.authority.storeId}
          AND outlet_id = ${input.authority.outletId}
        LIMIT 1
      `;
      const summary = decodeSnapshotSummary(snapshotRows[0]?.snapshot_json);
      if (!summary) throw new ImportModuleNotFound();
      requireSnapshotVersion(summary, input.expectedVersion);
      const evidenceRows = await readPostgresEvidenceSample(
        db,
        input.snapshotId,
        input.maxRows,
      );
      return mappingInputFromEvidence(summary, evidenceRows, input.maxRows);
    },
    async materializeSourceSkus(input) {
      const db = await ensureSchema();
      const snapshotRows = await db<readonly { snapshot_json: unknown }[]>`
        SELECT snapshot_json
        FROM zapna_v5_import_snapshots
        WHERE snapshot_id = ${input.snapshotId}
          AND actor_id = ${input.authority.actorId}
          AND store_id = ${input.authority.storeId}
          AND outlet_id = ${input.authority.outletId}
        LIMIT 1
      `;
      const summary = decodeSnapshotSummary(snapshotRows[0]?.snapshot_json);
      if (!summary) throw new ImportModuleNotFound();
      const selection = requireSourceSkuMaterializationProfile(
        summary,
        input.expectedVersion,
        input.mappingProfile,
      );
      const evidence: SourceEvidenceRow[] = [];
      let afterSourceRowNumber = 0;
      while (true) {
        const chunk = await readPostgresEvidenceChunk(
          db,
          input.snapshotId,
          afterSourceRowNumber,
        );
        if (chunk.length === 0) break;
        evidence.push(...chunk);
        afterSourceRowNumber = chunk.at(-1)!.sourceRowNumber;
      }
      return materializeSourceSkuEvidence(
        input.mappingProfile,
        selection,
        evidence,
      );
    },
    async *scanSourceEvidence(input) {
      const db = await ensureSchema();
      const snapshots = await db<readonly {
        snapshot_id: string;
        snapshot_json: unknown;
      }[]>`
        SELECT snapshot_id, snapshot_json
        FROM zapna_v5_import_snapshots
        WHERE snapshot_id = ${input.snapshotId}
          AND actor_id = ${input.authority.actorId}
          AND store_id = ${input.authority.storeId}
          AND outlet_id = ${input.authority.outletId}
        LIMIT 1
      `;
      if (!snapshots[0]) throw new ImportModuleNotFound();
      const summary = decodeSnapshotSummary(snapshots[0].snapshot_json);
      if (!summary) throw new Error("Stored Import Snapshot is incompatible.");
      requireSnapshotVersion(summary, input.expectedVersion);
      let afterSourceRowNumber = 0;
      while (true) {
        const evidence = await readPostgresEvidenceChunk(
          db,
          input.snapshotId,
          afterSourceRowNumber,
        );
        if (evidence.length === 0) return;
        for (const row of evidence) yield row;
        afterSourceRowNumber = evidence.at(-1)!.sourceRowNumber;
      }
    },
    async close() {
      const active = sql;
      sql = null;
      schemaReady = null;
      if (active) await active.end({ timeout: 5 });
    },
  };
}

export function registerImportSnapshotRoutes(
  app: FastifyInstance,
  importModule: ImportModule | undefined,
  authorityProvider: PilotAuthorityProvider | undefined,
  operatorWebOrigin: string | null | undefined,
): void {
  for (const contentType of [
    "text/csv",
    "application/csv",
    "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
  ]) {
    if (!app.hasContentTypeParser(contentType)) {
      app.addContentTypeParser(
        contentType,
        { parseAs: "buffer", bodyLimit: MAX_UPLOAD_BYTES },
        (_request, body, done) => done(null, body),
      );
    }
  }

  const preflight = async (
    request: { headers: IncomingHttpHeaders },
    reply: FastifyReply,
  ) => {
    if (rejectOperatorCors(request.headers, reply, operatorWebOrigin)) return;
    const requestedMethod = scalarHeader(
      request.headers["access-control-request-method"],
    )?.toUpperCase();
    if (!requestedMethod || !IMPORT_CORS_METHODS.has(requestedMethod)) {
      return reply.code(405).send({
        code: "import_snapshot.cors_method_not_allowed",
        title: "This browser import method is not allowed.",
      });
    }
    const requestedHeaders = (
      scalarHeader(request.headers["access-control-request-headers"]) ?? ""
    )
      .split(",")
      .map((value) => value.trim().toLowerCase())
      .filter(Boolean);
    if (requestedHeaders.some((header) => !IMPORT_CORS_HEADERS.has(header))) {
      return reply.code(403).send({
        code: "import_snapshot.cors_header_not_allowed",
        title: "This browser import header is not allowed.",
      });
    }
    reply.header("access-control-allow-methods", "GET, POST, PUT, OPTIONS");
    reply.header(
      "access-control-allow-headers",
      "content-type, idempotency-key, x-zapna-file-name",
    );
    reply.header("access-control-max-age", "600");
    return reply.code(204).send();
  };
  app.options("/api/v1/operator/import-snapshots", preflight);
  app.options("/api/v1/operator/import-snapshots/*", preflight);

  app.post(
    "/api/v1/operator/import-snapshots",
    { bodyLimit: MAX_UPLOAD_BYTES },
    async (request, reply) => {
      if (rejectOperatorCors(request.headers, reply, operatorWebOrigin)) return;
      if (rejectBrowserAuthorityHeaders(request.headers, reply)) return;
      const authority = await requireAuthority(
        reply,
        authorityProvider,
        "catalog.import.run.create",
      );
      if (!authority) return;
      if (!importModule) {
        return reply.code(503).send({
          code: "import_snapshot.persistence_unavailable",
          title: "Durable inventory import storage is unavailable.",
        });
      }
      if (!Buffer.isBuffer(request.body)) {
        return reply.code(415).send({
          code: "import_snapshot.unsupported_content_type",
          title: "Upload a CSV or XLSX inventory file.",
        });
      }

      const fileNameHeader = scalarHeader(request.headers["x-zapna-file-name"]);
      const idempotencyKey = scalarHeader(request.headers["idempotency-key"]);
      const contentType = canonicalContentType(request.headers["content-type"]);
      if (!fileNameHeader || !idempotencyKey) {
        return reply.code(400).send({
          code: "import_snapshot.upload_metadata_required",
          title: "A file name and idempotency key are required.",
        });
      }
      const fileName = decodeUploadFileNameHeader(fileNameHeader);
      if (!validUploadFileName(fileName) || !validIdempotencyKey(idempotencyKey)) {
        return reply.code(400).send({
          code: "import_snapshot.upload_metadata_invalid",
          title: "Use a bounded CSV/XLSX file name and idempotency key.",
        });
      }
      if (!isSupportedContentType(contentType)) {
        return reply.code(415).send({
          code: "import_snapshot.unsupported_content_type",
          title: "Upload a CSV or XLSX inventory file.",
        });
      }
      if (request.body.length === 0) {
        return reply.code(400).send({
          code: "import_snapshot.empty_file",
          title: "The inventory file is empty.",
        });
      }
      if (!fileMetadataMatches(fileName, contentType, request.body)) {
        return reply.code(415).send({
          code: "import_snapshot.file_type_mismatch",
          title: "The file name, content type, and file bytes must describe the same CSV or XLSX format.",
        });
      }

      try {
        const snapshot = await importModule.submit({
          authority,
          fileName,
          contentType,
          idempotencyKey,
          bytes: request.body,
        });
        return reply.code(201).send(snapshot);
      } catch (error) {
        if (error instanceof ImportModuleConflict) {
          return reply.code(409).send({
            code: error.code,
            title: error.message,
          });
        }
        if (error instanceof UnsupportedImportFile) {
          return reply.code(422).send({
            code: error.code,
            title: error.message,
          });
        }
        throw error;
      }
    },
  );

  app.get(
    "/api/v1/operator/import-snapshots/current",
    async (request, reply) => {
      if (rejectOperatorCors(request.headers, reply, operatorWebOrigin)) return;
      if (rejectBrowserAuthorityHeaders(request.headers, reply)) return;
      const authority = await requireAuthority(
        reply,
        authorityProvider,
        "catalog.import.run.read",
      );
      if (!authority) return;
      if (!importModule) return persistenceUnavailable(reply);
      const snapshot = await importModule.readCurrent({ authority });
      if (!snapshot) return snapshotNotFound(reply);
      return reply.send(snapshot);
    },
  );

  app.get<{ Params: { snapshotId: string } }>(
    "/api/v1/operator/import-snapshots/:snapshotId",
    async (request, reply) => {
      if (rejectOperatorCors(request.headers, reply, operatorWebOrigin)) return;
      if (rejectBrowserAuthorityHeaders(request.headers, reply)) return;
      const authority = await requireAuthority(
        reply,
        authorityProvider,
        "catalog.import.run.read",
      );
      if (!authority) return;
      if (!importModule) return persistenceUnavailable(reply);
      const snapshot = await importModule.read({
        authority,
        snapshotId: request.params.snapshotId,
      });
      if (!snapshot) return snapshotNotFound(reply);
      return reply.send(snapshot);
    },
  );

  app.get<{
    Params: { snapshotId: string };
    Querystring: {
      expectedVersion?: string;
      sheetName?: string;
      headerRowNumber?: string;
    };
  }>(
    "/api/v1/operator/import-snapshots/:snapshotId/table-preview",
    async (request, reply) => {
      if (rejectOperatorCors(request.headers, reply, operatorWebOrigin)) return;
      if (rejectBrowserAuthorityHeaders(request.headers, reply)) return;
      const authority = await requireAuthority(
        reply,
        authorityProvider,
        "catalog.import.validate",
      );
      if (!authority) return;
      if (!importModule) return persistenceUnavailable(reply);
      const expectedVersion = parsePositiveIntegerQuery(request.query.expectedVersion);
      const headerRowNumber = parsePositiveIntegerQuery(request.query.headerRowNumber);
      const sheetName = request.query.sheetName;
      if (expectedVersion === null || headerRowNumber === null || !nonEmpty(sheetName)) {
        return reply.code(400).send({
          code: "import_snapshot.table_preview_required",
          title: "Choose a detected table and header row using the current snapshot version.",
        });
      }

      try {
        const preview = await importModule.previewTable({
          authority,
          snapshotId: request.params.snapshotId,
          expectedVersion,
          sheetName,
          headerRowNumber,
        });
        return reply.send(preview);
      } catch (error) {
        if (error instanceof ImportModuleNotFound) return snapshotNotFound(reply);
        if (error instanceof ImportModuleConflict) {
          return reply.code(409).send({ code: error.code, title: error.message });
        }
        if (error instanceof InvalidImportSelection) {
          return reply.code(422).send({ code: error.code, title: error.message });
        }
        throw error;
      }
    },
  );

  app.put<{
    Params: { snapshotId: string };
    Body: {
      expectedVersion?: unknown;
      sheetName?: unknown;
      headerRowNumber?: unknown;
    };
  }>(
    "/api/v1/operator/import-snapshots/:snapshotId/table-selection",
    async (request, reply) => {
      if (rejectOperatorCors(request.headers, reply, operatorWebOrigin)) return;
      if (rejectBrowserAuthorityHeaders(request.headers, reply)) return;
      const authority = await requireAuthority(
        reply,
        authorityProvider,
        "catalog.import.validate",
      );
      if (!authority) return;
      if (!importModule) return persistenceUnavailable(reply);
      if (
        typeof request.body?.expectedVersion !== "number" ||
        typeof request.body?.sheetName !== "string" ||
        typeof request.body?.headerRowNumber !== "number"
      ) {
        return reply.code(400).send({
          code: "import_snapshot.table_selection_required",
          title: "Choose a detected table using the current snapshot version.",
        });
      }

      try {
        const snapshot = await importModule.selectTable({
          authority,
          snapshotId: request.params.snapshotId,
          expectedVersion: request.body.expectedVersion,
          sheetName: request.body.sheetName,
          headerRowNumber: request.body.headerRowNumber,
        });
        return reply.send(snapshot);
      } catch (error) {
        if (error instanceof ImportModuleNotFound) return snapshotNotFound(reply);
        if (error instanceof ImportModuleConflict) {
          return reply.code(409).send({ code: error.code, title: error.message });
        }
        if (error instanceof InvalidImportSelection) {
          return reply.code(422).send({ code: error.code, title: error.message });
        }
        throw error;
      }
    },
  );
}

const MAX_UPLOAD_BYTES = 64 * 1024 * 1024;
const MAX_FILE_NAME_LENGTH = 255;
const MAX_IDEMPOTENCY_KEY_LENGTH = 200;
const MAX_XLSX_FILE_BYTES = 50 * 1024 * 1024;
const MAX_XLSX_ENTRIES = 4096;
const MAX_XLSX_ENTRY_UNCOMPRESSED_BYTES = 32 * 1024 * 1024;
const MAX_XLSX_TOTAL_UNCOMPRESSED_BYTES = 128 * 1024 * 1024;
const MAX_SOURCE_ROWS = 200_000;
const MAX_SOURCE_COLUMNS = 256;
const MAX_SOURCE_CELLS = 5_000_000;
const MAX_CELL_CHARACTERS = 32_768;
const MAX_MAPPING_SAMPLE_ROWS = 50;
const EVIDENCE_WRITE_BATCH_SIZE = 250;
const EVIDENCE_SCAN_BATCH_SIZE = 250;
const IMPORT_CORS_METHODS = new Set(["GET", "POST", "PUT"]);
const IMPORT_CORS_HEADERS = new Set([
  "content-type",
  "idempotency-key",
  "x-zapna-file-name",
]);
const HEADER_SCAN_LIMIT = 25;
const MIN_PRODUCT_LIKE_SHEET_SCORE = 24;
const AMBIGUOUS_SHEET_SCORE_MARGIN = 8;
const AMBIGUOUS_SHEET_RELATIVE_MARGIN = 0.08;
const KNOWN_PRODUCT_HEADERS = new Set([
  "itemcode",
  "barcode",
  "itemname",
  "mrp",
  "sellingprice",
  "closingstock",
  "group",
  "sku",
  "title",
  "price",
  "stock",
  "product",
  "productname",
  "description",
  "specifications",
  "category",
  "qty",
  "quantity",
]);

export class ImportModuleConflict extends Error {
  constructor(
    readonly code: string,
    message: string,
  ) {
    super(message);
  }
}

class UnsupportedImportFile extends Error {
  constructor(
    readonly code: string,
    message: string,
  ) {
    super(message);
  }
}

export class InvalidImportSelection extends Error {
  constructor(
    readonly code: string,
    message: string,
  ) {
    super(message);
  }
}

export class ImportModuleNotFound extends Error {}

async function requireAuthority(
  reply: FastifyReply,
  provider: PilotAuthorityProvider | undefined,
  capability: string,
): Promise<PilotAuthority | null> {
  let authority: PilotAuthority | null = null;
  try {
    authority = provider ? await provider() : null;
  } catch {
    authority = null;
  }
  if (!validAuthority(authority)) {
    reply.code(503).send({
      code: "pilot_authority.unavailable",
      title: "The configured pilot authority is unavailable.",
    });
    return null;
  }
  if (!authority.capabilities.includes(capability)) {
    reply.code(403).send({
      code: "pilot_authority.capability_required",
      title: "The configured pilot actor is not allowed to perform this operation.",
    });
    return null;
  }
  return authority;
}

function validAuthority(value: PilotAuthority | null): value is PilotAuthority {
  return value !== null &&
    nonEmpty(value.actorId) &&
    nonEmpty(value.storeId) &&
    nonEmpty(value.outletId) &&
    Array.isArray(value.capabilities) &&
    value.capabilities.every(nonEmpty);
}

function validCapabilityToken(value: string): boolean {
  return /^[a-z0-9]+(?:[._:-][a-z0-9]+)*$/i.test(value) && value.length <= 128;
}

async function detectTables(
  contentType: string,
  bytes: Buffer,
): Promise<ImportSnapshotDetection> {
  const tables = await readSourceTables(contentType, bytes);
  const analyzed = tables.flatMap((table) => {
    const analysis = analyzeSourceTable(table.rows);
    if (!analysis) return [];
    const { headerIndex, score } = analysis;
    const headers = trimTrailingEmpty(
      table.rows[headerIndex]!.map((value) => value.trim()),
    );
    const detectedRowCount = table.rows
      .slice(headerIndex + 1)
      .filter((row) => row.some((value) => value.trim() !== "")).length;
    if (detectedRowCount === 0) return [];
    return [{
      score,
      table: {
        sheetName: table.sheetName,
        suggestedHeaderRowNumber: headerIndex + 1,
        headers,
        detectedRowCount,
      } satisfies DetectedTable,
    }];
  });
  if (analyzed.length === 0) {
    throw new UnsupportedImportFile(
      "import_snapshot.no_table_detected",
      "No inventory table was detected in this file.",
    );
  }
  const selection = selectBestDetectedTable(analyzed);
  return {
    tables: analyzed.map((entry) => entry.table),
    suggestedSheetName: selection.suggestedSheetName,
    ambiguous: selection.ambiguous,
  };
}

function analyzeSourceTable(
  rows: readonly (readonly string[])[],
): Readonly<{ headerIndex: number; score: number }> | null {
  const candidates = rows
    .slice(0, HEADER_SCAN_LIMIT)
    .map((row, index) => ({
      index,
      score: scoreHeaderCandidate(row, rows, index),
    }))
    .sort((left, right) => right.score - left.score || left.index - right.index);
  const best = candidates[0];
  if (!best || best.score <= 0) return null;
  return { headerIndex: best.index, score: best.score };
}

function selectBestDetectedTable(
  analyzed: readonly Readonly<{ score: number; table: DetectedTable }>[],
): Readonly<{ suggestedSheetName: string | null; ambiguous: boolean }> {
  if (analyzed.length === 1) {
    return { suggestedSheetName: analyzed[0]!.table.sheetName, ambiguous: false };
  }
  const ranked = analyzed
    .map((entry, index) => ({ index, score: entry.score }))
    .sort((left, right) => right.score - left.score || left.index - right.index);
  const best = ranked[0]!;
  const runnerUp = ranked[1];
  if (!runnerUp) {
    return {
      suggestedSheetName: analyzed[best.index]!.table.sheetName,
      ambiguous: false,
    };
  }
  const allowedMargin = Math.max(
    AMBIGUOUS_SHEET_SCORE_MARGIN,
    best.score * AMBIGUOUS_SHEET_RELATIVE_MARGIN,
  );
  const ambiguous = runnerUp.score >= MIN_PRODUCT_LIKE_SHEET_SCORE &&
    best.score - runnerUp.score <= allowedMargin;
  return {
    suggestedSheetName: ambiguous ? null : analyzed[best.index]!.table.sheetName,
    ambiguous,
  };
}

function scoreHeaderCandidate(
  row: readonly string[],
  rows: readonly (readonly string[])[],
  rowIndex: number,
): number {
  const nonEmpty = row.map((cell) => cell.trim()).filter(Boolean);
  if (nonEmpty.length < 2) return 0;
  const normalized = nonEmpty.map(normalizeHeader);
  const knownHitCount = normalized.filter((cell) => KNOWN_PRODUCT_HEADERS.has(cell)).length;
  const uniqueRatio = new Set(normalized).size / normalized.length;
  const textualRatio = nonEmpty.filter((cell) => !looksNumeric(cell)).length / nonEmpty.length;
  const nextRows = rows
    .slice(rowIndex + 1, rowIndex + 5)
    .filter((candidate) => candidate.some((cell) => cell.trim().length > 0));
  const repeatedRecordEvidence = nextRows.length === 0
    ? 0
    : nextRows.reduce((total, candidate) => {
        const populated = candidate.filter((cell) => cell.trim().length > 0).length;
        return total + Math.min(populated / nonEmpty.length, 1);
      }, 0) / nextRows.length;
  return knownHitCount * 12 +
    nonEmpty.length * 0.5 +
    uniqueRatio * 2 +
    textualRatio * 2 +
    repeatedRecordEvidence * 5;
}

function normalizeHeader(value: string): string {
  return value.toLowerCase().replace(/[^a-z0-9]+/g, "");
}

function looksNumeric(value: string): boolean {
  return /^[-+]?\d+(?:\.\d+)?$/.test(value.trim());
}

type SourceTable = Readonly<{
  sheetName: string;
  rows: readonly (readonly string[])[];
  implicitTrailingBlanks: boolean;
}>;

async function readSourceTables(
  contentType: string,
  bytes: Buffer,
): Promise<readonly SourceTable[]> {
  if (isCsvContentType(contentType)) {
    let source: string;
    try {
      source = new TextDecoder("utf-8", { fatal: true }).decode(bytes);
    } catch {
      throw new UnsupportedImportFile(
        "import_snapshot.invalid_csv_encoding",
        "The CSV must use valid UTF-8 text.",
      );
    }
    const rows = parseCsv(source);
    validateSourceRows(rows, "CSV");
    return [{
      sheetName: "CSV",
      rows,
      implicitTrailingBlanks: false,
    }];
  }
  validateXlsxArchive(bytes);
  const workbookBytes = xlsxBytesForExcelJs(bytes);
  const workbook = new ExcelJS.Workbook();
  try {
    await workbook.xlsx.load(
      workbookBytes as unknown as Parameters<typeof workbook.xlsx.load>[0],
    );
  } catch {
    throw new UnsupportedImportFile(
      "import_snapshot.malformed_xlsx",
      "The XLSX workbook could not be read.",
    );
  }

  const tables: SourceTable[] = [];
  for (const worksheet of workbook.worksheets) {
    const rows = worksheetRows(worksheet);
    validateSourceRows(rows, worksheet.name);
    if (rows.some((row) => row.some((value) => value.trim() !== ""))) {
      tables.push({
        sheetName: worksheet.name,
        rows,
        implicitTrailingBlanks: true,
      });
    }
  }
  if (tables.length === 0) {
    throw new UnsupportedImportFile(
      "import_snapshot.no_table_detected",
      "No inventory table was detected in this workbook.",
    );
  }
  return tables;
}

function worksheetRows(worksheet: ExcelJS.Worksheet): readonly (readonly string[])[] {
  if (worksheet.rowCount > MAX_SOURCE_ROWS || worksheet.columnCount > MAX_SOURCE_COLUMNS) {
    throw new UnsupportedImportFile(
      "import_snapshot.table_too_large",
      "The workbook table exceeds the bounded row or column limit.",
    );
  }
  const rows: string[][] = [];
  let cellCount = 0;
  for (let rowNumber = 1; rowNumber <= worksheet.rowCount; rowNumber += 1) {
    const row = worksheet.getRow(rowNumber);
    const width = row.cellCount;
    if (width > MAX_SOURCE_COLUMNS) {
      throw new UnsupportedImportFile(
        "import_snapshot.table_too_large",
        "The workbook table exceeds the bounded column limit.",
      );
    }
    const values: string[] = [];
    for (let columnNumber = 1; columnNumber <= width; columnNumber += 1) {
      const value = cellText(row.getCell(columnNumber));
      if (value.length > MAX_CELL_CHARACTERS) {
        throw new UnsupportedImportFile(
          "import_snapshot.cell_too_large",
          "A workbook cell exceeds the bounded text limit.",
        );
      }
      values.push(value);
      cellCount += 1;
      if (cellCount > MAX_SOURCE_CELLS) {
        throw new UnsupportedImportFile(
          "import_snapshot.table_too_large",
          "The workbook table exceeds the bounded cell limit.",
        );
      }
    }
    rows.push(values);
  }
  return rows;
}

function buildSourceEvidence(
  rows: readonly (readonly string[])[],
  headerIndex: number,
  headerWidth: number,
  implicitTrailingBlanks: boolean,
): readonly SourceEvidenceRow[] {
  const evidence: SourceEvidenceRow[] = [];
  for (let index = headerIndex + 1; index < rows.length; index += 1) {
    const values = [...rows[index]!];
    if (values.every((value) => value.trim() === "")) continue;
    const extraValues = values
      .slice(headerWidth)
      .filter((value) => value.trim() !== "");
    const issues: SourceEvidenceIssue[] = [];
    if ((!implicitTrailingBlanks && values.length < headerWidth) || extraValues.length > 0) {
      issues.push({
        code: "import_snapshot.column_count_mismatch",
        message: "This row does not match the selected header column count.",
      });
    }
    evidence.push({
      sourceRowNumber: index + 1,
      values,
      rowHash: sourceRowHash(index + 1, values),
      issues,
    });
  }
  return evidence;
}

async function prepareTableSelection(
  current: ImportSnapshotSummary,
  bytes: Buffer,
  sheetName: string,
  headerRowNumber: number,
): Promise<Readonly<{
  summary: ImportSnapshotSummary;
  evidence: readonly SourceEvidenceRow[];
}>> {
  const resolved = await resolveTableSelection(
    current,
    bytes,
    sheetName,
    headerRowNumber,
  );
  const evidence = buildSourceEvidence(
    resolved.table.rows,
    resolved.headerIndex,
    resolved.headers.length,
    resolved.table.implicitTrailingBlanks,
  );
  const parserError = evidence.filter((row) => row.issues.length > 0).length;
  const selection: ImportSnapshotSelection = {
    sheetName: resolved.table.sheetName,
    headerRowNumber,
    headers: resolved.headers,
    sourceShapeHash: sourceShapeHash(resolved.table.sheetName, headerRowNumber, resolved.headers),
    counts: {
      detected: evidence.length,
      parseValid: evidence.length - parserError,
      parserError,
    },
  };
  return {
    evidence,
    summary: {
      ...current,
      version: current.version + 1,
      state: "ready_for_mapping",
      selection,
    },
  };
}

async function prepareTablePreview(
  current: ImportSnapshotSummary,
  bytes: Buffer,
  sheetName: string,
  headerRowNumber: number,
): Promise<ImportSnapshotTablePreview> {
  const resolved = await resolveTableSelection(
    current,
    bytes,
    sheetName,
    headerRowNumber,
  );
  return {
    sheetName: resolved.table.sheetName,
    headerRowNumber,
    headers: resolved.headers,
    detectedRowCount: resolved.detectedRowCount,
  };
}

async function resolveTableSelection(
  current: ImportSnapshotSummary,
  bytes: Buffer,
  sheetName: string,
  headerRowNumber: number,
): Promise<Readonly<{
  table: SourceTable;
  headerIndex: number;
  headers: readonly string[];
  detectedRowCount: number;
}>> {
  if (!current.detection.tables.some((table) => table.sheetName === sheetName)) {
    throw new InvalidImportSelection(
      "import_snapshot.table_not_found",
      "Choose one of the detected workbook tables.",
    );
  }
  const tables = await readSourceTables(current.file.contentType, bytes);
  const table = tables.find((candidate) => candidate.sheetName === sheetName);
  if (!table) {
    throw new InvalidImportSelection(
      "import_snapshot.table_not_found",
      "Choose one of the detected workbook tables.",
    );
  }
  if (
    !Number.isSafeInteger(headerRowNumber) ||
    headerRowNumber < 1 ||
    headerRowNumber > table.rows.length
  ) {
    throw new InvalidImportSelection(
      "import_snapshot.invalid_header_row",
      "Choose a valid header row from the selected table.",
    );
  }

  const headerIndex = headerRowNumber - 1;
  const headers = trimTrailingEmpty(
    table.rows[headerIndex]!.map((value) => value.trim()),
  );
  if (headers.length === 0 || headers.every((value) => value === "")) {
    throw new InvalidImportSelection(
      "import_snapshot.invalid_header_row",
      "The selected header row does not contain inventory columns.",
    );
  }
  const detectedRowCount = table.rows
    .slice(headerIndex + 1)
    .filter((row) => row.some((value) => value.trim() !== "")).length;
  if (detectedRowCount === 0) {
    throw new InvalidImportSelection(
      "import_snapshot.invalid_header_row",
      "Choose a header row that leaves at least one inventory source row.",
    );
  }
  return {
    table,
    headerIndex,
    headers,
    detectedRowCount,
  };
}

function mappingInputFromEvidence(
  summary: ImportSnapshotSummary,
  evidence: readonly SourceEvidenceRow[],
  maxRows: number,
): ImportMappingInput {
  if (
    summary.state !== "ready_for_mapping" ||
    !summary.selection
  ) {
    throw new InvalidImportSelection(
      "import_snapshot.table_selection_required",
      "Confirm the source table before preparing mapping input.",
    );
  }
  if (!Number.isSafeInteger(maxRows) || maxRows < 1 || maxRows > MAX_MAPPING_SAMPLE_ROWS) {
    throw new InvalidImportSelection(
      "import_snapshot.invalid_mapping_sample_size",
      `Mapping input is limited to 1 through ${MAX_MAPPING_SAMPLE_ROWS} representative rows.`,
    );
  }
  const validRows = evidence.filter((row) => row.issues.length === 0);
  const sampleRows = representativeRows(validRows, maxRows).map((row) => ({
    sourceRowNumber: row.sourceRowNumber,
    values: row.values,
  }));
  return {
    snapshotId: summary.snapshotId,
    version: summary.version,
    sourceShape: {
      sheetName: summary.selection.sheetName,
      headerRowNumber: summary.selection.headerRowNumber,
      headers: summary.selection.headers,
      sourceShapeHash: summary.selection.sourceShapeHash,
    },
    sampleRows,
  };
}

function requireSourceSkuMaterializationProfile(
  summary: ImportSnapshotSummary,
  expectedVersion: number,
  profile: SourceSkuMappingProfile,
): ImportSnapshotSelection {
  requireSnapshotVersion(summary, expectedVersion);
  if (summary.state !== "ready_for_mapping" || !summary.selection) {
    throw new InvalidImportSelection(
      "import_snapshot.table_selection_required",
      "Confirm the source table before materializing Source SKUs.",
    );
  }
  const binding = profile.importSnapshot;
  const selection = summary.selection;
  if (
    profile.confirmationState !== "human_confirmed" ||
    binding.snapshotId !== summary.snapshotId ||
    binding.version !== summary.version ||
    binding.sourceShapeHash !== selection.sourceShapeHash ||
    profile.sourceShape.sheetName !== selection.sheetName ||
    profile.sourceShape.headerRowNumber !== selection.headerRowNumber ||
    profile.sourceShape.headers.length !== selection.headers.length ||
    !profile.sourceShape.headers.every((header, index) => header === selection.headers[index])
  ) {
    throw new ImportModuleConflict(
      "mapping.profile_snapshot_mismatch",
      "The confirmed Mapping Profile does not belong to this Import Snapshot source shape.",
    );
  }
  return selection;
}

function representativeRows(
  rows: readonly SourceEvidenceRow[],
  maxRows: number,
): readonly SourceEvidenceRow[] {
  if (rows.length <= maxRows) return rows;
  if (maxRows === 1) return [rows[0]!];
  const selected: SourceEvidenceRow[] = [];
  const seen = new Set<number>();
  for (let index = 0; index < maxRows; index += 1) {
    const position = Math.round(index * (rows.length - 1) / (maxRows - 1));
    if (seen.has(position)) continue;
    seen.add(position);
    selected.push(rows[position]!);
  }
  return selected;
}

async function readPostgresEvidenceChunk(
  db: ImportSqlClient,
  snapshotId: string,
  afterSourceRowNumber: number,
): Promise<readonly SourceEvidenceRow[]> {
  const rows = await db<readonly {
    source_row_number: number;
    values_text: string[];
    row_hash: string;
    issues_json: unknown;
  }[]>`
    SELECT source_row_number, values_text, row_hash, issues_json
    FROM zapna_v5_import_source_evidence
    WHERE snapshot_id = ${snapshotId}
      AND source_row_number > ${afterSourceRowNumber}
    ORDER BY source_row_number
    LIMIT ${EVIDENCE_SCAN_BATCH_SIZE}
  `;
  return decodePostgresEvidenceRows(rows);
}

async function readPostgresEvidenceSample(
  db: ImportSqlClient,
  snapshotId: string,
  maxRows: number,
): Promise<readonly SourceEvidenceRow[]> {
  if (!Number.isSafeInteger(maxRows) || maxRows < 1 || maxRows > MAX_MAPPING_SAMPLE_ROWS) {
    throw new InvalidImportSelection(
      "import_snapshot.invalid_mapping_sample_size",
      `Mapping input is limited to 1 through ${MAX_MAPPING_SAMPLE_ROWS} representative rows.`,
    );
  }
  const countRows = await db<readonly { count: number }[]>`
    SELECT count(*)::integer AS count
    FROM zapna_v5_import_source_evidence
    WHERE snapshot_id = ${snapshotId}
      AND issues_json IN ('[]'::jsonb, '"[]"'::jsonb)
  `;
  const count = countRows[0]?.count ?? 0;
  if (count === 0) return [];
  const offsets = representativeOffsets(count, maxRows);
  const sample: SourceEvidenceRow[] = [];
  for (const offset of offsets) {
    const rows = await db<readonly {
      source_row_number: number;
      values_text: string[];
      row_hash: string;
      issues_json: unknown;
    }[]>`
      SELECT source_row_number, values_text, row_hash, issues_json
      FROM zapna_v5_import_source_evidence
      WHERE snapshot_id = ${snapshotId}
        AND issues_json IN ('[]'::jsonb, '"[]"'::jsonb)
      ORDER BY source_row_number
      OFFSET ${offset}
      LIMIT 1
    `;
    if (rows[0]) sample.push(...decodePostgresEvidenceRows(rows));
  }
  return sample;
}

function decodePostgresEvidenceRows(
  rows: readonly Readonly<{
    source_row_number: number;
    values_text: string[];
    row_hash: string;
    issues_json: unknown;
  }>[],
): readonly SourceEvidenceRow[] {
  return rows.map((row) => {
    const issues = decodeEvidenceIssues(row.issues_json);
    if (!issues) throw new Error("Stored Import Snapshot source evidence is incompatible.");
    return {
      sourceRowNumber: row.source_row_number,
      values: row.values_text,
      rowHash: row.row_hash,
      issues,
    };
  });
}

function representativeOffsets(count: number, maxRows: number): readonly number[] {
  if (count <= maxRows) return Array.from({ length: count }, (_, index) => index);
  if (maxRows === 1) return [0];
  const offsets: number[] = [];
  const seen = new Set<number>();
  for (let index = 0; index < maxRows; index += 1) {
    const offset = Math.round(index * (count - 1) / (maxRows - 1));
    if (!seen.has(offset)) {
      seen.add(offset);
      offsets.push(offset);
    }
  }
  return offsets;
}

function decodeEvidenceIssues(value: unknown): readonly SourceEvidenceIssue[] | null {
  if (typeof value === "string") {
    try {
      value = JSON.parse(value);
    } catch {
      return null;
    }
  }
  if (!Array.isArray(value)) return null;
  const issues: SourceEvidenceIssue[] = [];
  for (const issue of value) {
    if (!isRecord(issue) || typeof issue.code !== "string" || typeof issue.message !== "string") {
      return null;
    }
    issues.push({ code: issue.code, message: issue.message });
  }
  return issues;
}

function sourceRowHash(sourceRowNumber: number, values: readonly string[]): string {
  return `sha256:${createHash("sha256")
    .update(JSON.stringify([sourceRowNumber, values]))
    .digest("hex")}`;
}

function sourceShapeHash(
  sheetName: string,
  headerRowNumber: number,
  headers: readonly string[],
): string {
  return `sha256:${createHash("sha256")
    .update(JSON.stringify([sheetName, headerRowNumber, headers]))
    .digest("hex")}`;
}

function trimTrailingEmpty(values: readonly string[]): string[] {
  const result = [...values];
  while (result.length > 0 && result[result.length - 1] === "") result.pop();
  return result;
}

function readAuthorizedSnapshot(
  snapshots: ReadonlyMap<string, StoredSnapshot>,
  authority: PilotAuthority,
  snapshotId: string,
): StoredSnapshot | null {
  const snapshot = snapshots.get(snapshotId);
  if (!snapshot) return null;
  return snapshot.actorId === authority.actorId &&
    snapshot.summary.scope.storeId === authority.storeId &&
    snapshot.summary.scope.outletId === authority.outletId
    ? snapshot
    : null;
}

function authorityKey(authority: PilotAuthority): string {
  return [authority.actorId, authority.storeId, authority.outletId].join("\u0000");
}

function sameUploadIdentity(
  summary: ImportSnapshotSummary,
  fileName: string,
  contentType: string,
  sha256: string,
): boolean {
  return summary.file.sha256 === sha256 &&
    summary.file.name === fileName &&
    summary.file.contentType === canonicalContentType(contentType);
}

function requireSnapshotVersion(
  summary: ImportSnapshotSummary,
  expectedVersion: number,
): void {
  if (
    !Number.isSafeInteger(expectedVersion) ||
    expectedVersion < 1 ||
    summary.version !== expectedVersion
  ) {
    throw new ImportModuleConflict(
      "import_snapshot.version_conflict",
      "The Import Snapshot changed. Refresh before reading source evidence.",
    );
  }
}

function decodeSnapshotSummary(value: unknown): ImportSnapshotSummary | null {
  if (!isRecord(value)) return null;
  if (
    typeof value.snapshotId !== "string" ||
    typeof value.version !== "number" ||
    !Number.isSafeInteger(value.version) ||
    value.version < 1 ||
    (value.state !== "awaiting_table_selection" && value.state !== "ready_for_mapping") ||
    !isRecord(value.scope) ||
    typeof value.scope.storeId !== "string" ||
    typeof value.scope.outletId !== "string" ||
    !isRecord(value.file) ||
    typeof value.file.name !== "string" ||
    typeof value.file.contentType !== "string" ||
    typeof value.file.sizeBytes !== "number" ||
    !Number.isSafeInteger(value.file.sizeBytes) ||
    value.file.sizeBytes < 0 ||
    typeof value.file.sha256 !== "string" ||
    !/^sha256:[0-9a-f]{64}$/.test(value.file.sha256) ||
    !isRecord(value.detection) ||
    !Array.isArray(value.detection.tables)
  ) return null;
  return value as ImportSnapshotSummary;
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null && !Array.isArray(value);
}

function persistenceUnavailable(reply: FastifyReply) {
  return reply.code(503).send({
    code: "import_snapshot.persistence_unavailable",
    title: "Durable inventory import storage is unavailable.",
  });
}

function snapshotNotFound(reply: FastifyReply) {
  return reply.code(404).send({
    code: "import_snapshot.not_found",
    title: "No Import Snapshot was found for the configured pilot scope.",
  });
}

function rejectOperatorCors(
  headers: IncomingHttpHeaders,
  reply: FastifyReply,
  operatorWebOrigin: string | null | undefined,
): boolean {
  const origin = scalarHeader(headers.origin);
  if (!origin) return false;
  if (!operatorWebOrigin) {
    reply.code(503).send({
      code: "import_snapshot.operator_origin_unavailable",
      title: "The configured Operator browser origin is unavailable.",
    });
    return true;
  }
  if (origin !== operatorWebOrigin) {
    reply.code(403).send({
      code: "import_snapshot.operator_origin_not_allowed",
      title: "This browser origin is not allowed to use the pilot import flow.",
    });
    return true;
  }
  reply.header("access-control-allow-origin", operatorWebOrigin);
  reply.header("vary", "Origin");
  return false;
}

function rejectBrowserAuthorityHeaders(
  headers: Readonly<Record<string, unknown>>,
  reply: FastifyReply,
): boolean {
  if (
    headers["x-zapna-actor-id"] === undefined &&
    headers["x-zapna-store-id"] === undefined &&
    headers["x-zapna-outlet-id"] === undefined
  ) return false;
  reply.code(400).send({
    code: "pilot_authority.browser_scope_not_allowed",
    title: "Pilot actor and supermarket scope are configured by the server.",
  });
  return true;
}

function cellText(cell: ExcelJS.Cell): string {
  if (cell.value === null || cell.value === undefined) return "";
  if (typeof cell.value === "object" && "result" in cell.value && cell.value.result !== undefined) {
    return String(cell.value.result);
  }
  return cell.text;
}

function parseCsv(input: string): readonly (readonly string[])[] {
  const source = input.charCodeAt(0) === 0xfeff ? input.slice(1) : input;
  const rows: string[][] = [];
  let row: string[] = [];
  let value = "";
  let quoted = false;
  let closedQuotedField = false;
  let cellCount = 0;

  const appendValue = (char: string): void => {
    value += char;
    if (value.length > MAX_CELL_CHARACTERS) {
      throw new UnsupportedImportFile(
        "import_snapshot.cell_too_large",
        "CSV contains a cell beyond the bounded text limit.",
      );
    }
  };
  const appendCell = (): void => {
    if (row.length >= MAX_SOURCE_COLUMNS || cellCount >= MAX_SOURCE_CELLS) {
      throw new UnsupportedImportFile(
        "import_snapshot.table_too_large",
        row.length >= MAX_SOURCE_COLUMNS
          ? "CSV exceeds the bounded column limit."
          : "CSV exceeds the bounded cell limit.",
      );
    }
    row.push(value);
    cellCount += 1;
    value = "";
  };
  const appendRow = (): void => {
    if (rows.length >= MAX_SOURCE_ROWS) {
      throw new UnsupportedImportFile(
        "import_snapshot.table_too_large",
        "CSV exceeds the bounded row limit.",
      );
    }
    rows.push(row);
    row = [];
  };

  for (let index = 0; index < source.length; index += 1) {
    const char = source[index]!;
    if (quoted) {
      if (char === '"') {
        if (source[index + 1] === '"') {
          appendValue('"');
          index += 1;
        } else {
          quoted = false;
          closedQuotedField = true;
        }
      } else {
        appendValue(char);
      }
      continue;
    }
    if (closedQuotedField) {
      if (char === ",") {
        appendCell();
        closedQuotedField = false;
      } else if (char === "\r" || char === "\n") {
        appendCell();
        appendRow();
        closedQuotedField = false;
        if (char === "\r" && source[index + 1] === "\n") index += 1;
      } else {
        throw new UnsupportedImportFile(
          "import_snapshot.malformed_csv",
          "The CSV contains characters after a closing quote.",
        );
      }
      continue;
    }
    if (char === '"' && value.length === 0) {
      quoted = true;
    } else if (char === ",") {
      appendCell();
    } else if (char === "\r" || char === "\n") {
      appendCell();
      appendRow();
      if (char === "\r" && source[index + 1] === "\n") index += 1;
    } else {
      appendValue(char);
    }
  }
  if (quoted) {
    throw new UnsupportedImportFile(
      "import_snapshot.malformed_csv",
      "The CSV contains an unterminated quoted field.",
    );
  }
  if (closedQuotedField || value.length > 0 || row.length > 0) {
    appendCell();
    appendRow();
  }
  return rows;
}

function fileSha256(bytes: Buffer): string {
  return `sha256:${createHash("sha256").update(bytes).digest("hex")}`;
}

function canonicalContentType(value: unknown): string {
  if (typeof value !== "string") return "";
  return value.split(";", 1)[0]!.trim().toLowerCase();
}

function isSupportedContentType(value: string): boolean {
  return isCsvContentType(value) ||
    value === "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet";
}

function isCsvContentType(value: string): boolean {
  return value === "text/csv" ||
    value === "application/csv";
}

function scalarHeader(value: string | string[] | undefined): string | null {
  return typeof value === "string" && value.trim() !== "" ? value.trim() : null;
}

function parsePositiveIntegerQuery(value: string | undefined): number | null {
  if (typeof value !== "string" || !/^[1-9]\d*$/.test(value)) return null;
  const parsed = Number(value);
  return Number.isSafeInteger(parsed) ? parsed : null;
}

function nonEmpty(value: unknown): value is string {
  return typeof value === "string" && value.trim() !== "";
}

function decodeUploadFileNameHeader(value: string): string | null {
  const marker = "zapna-utf8/";
  if (!value.startsWith(marker)) return value;
  const encoded = value.slice(marker.length);
  try {
    return decodeURIComponent(encoded);
  } catch {
    return null;
  }
}

function validUploadFileName(value: string | null): value is string {
  return value !== null && value.length <= MAX_FILE_NAME_LENGTH &&
    !/[\\/\u0000-\u001f\u007f]/.test(value) &&
    /\.(csv|xlsx)$/i.test(value);
}

function validIdempotencyKey(value: string): boolean {
  return value.length <= MAX_IDEMPOTENCY_KEY_LENGTH &&
    !/[\u0000-\u001f\u007f]/.test(value);
}

function fileMetadataMatches(
  fileName: string,
  contentType: string,
  bytes: Buffer,
): boolean {
  const lower = fileName.toLowerCase();
  if (lower.endsWith(".xlsx")) {
    return contentType === "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet" &&
      hasZipRecordSignature(bytes);
  }
  if (lower.endsWith(".csv")) {
    return isCsvContentType(contentType) &&
      !looksLikeZipArchive(bytes);
  }
  return false;
}

function validateSourceRows(
  rows: readonly (readonly string[])[],
  tableName: string,
): void {
  if (rows.length > MAX_SOURCE_ROWS) {
    throw new UnsupportedImportFile(
      "import_snapshot.table_too_large",
      `${tableName} exceeds the bounded row limit.`,
    );
  }
  let cellCount = 0;
  for (const row of rows) {
    if (row.length > MAX_SOURCE_COLUMNS) {
      throw new UnsupportedImportFile(
        "import_snapshot.table_too_large",
        `${tableName} exceeds the bounded column limit.`,
      );
    }
    cellCount += row.length;
    if (cellCount > MAX_SOURCE_CELLS) {
      throw new UnsupportedImportFile(
        "import_snapshot.table_too_large",
        `${tableName} exceeds the bounded cell limit.`,
      );
    }
    if (row.some((value) => value.length > MAX_CELL_CHARACTERS)) {
      throw new UnsupportedImportFile(
        "import_snapshot.cell_too_large",
        `${tableName} contains a cell beyond the bounded text limit.`,
      );
    }
    if (row.some((value) => value.includes("\u0000"))) {
      throw new UnsupportedImportFile(
        "import_snapshot.invalid_source_character",
        `${tableName} contains a source value with an unsupported NUL character.`,
      );
    }
  }
}

type ZipDirectoryEntry = Readonly<{
  name: string;
  method: number;
  compressedSize: number;
  uncompressedSize: number;
  localHeaderOffset: number;
}>;

function validateXlsxArchive(bytes: Buffer): void {
  if (bytes.length === 0 || bytes.length > MAX_XLSX_FILE_BYTES) {
    throw unsafeXlsx("XLSX file size");
  }
  const view = new DataView(bytes.buffer, bytes.byteOffset, bytes.byteLength);
  const endOffset = findZipEnd(view);
  const entryCount = view.getUint16(endOffset + 10, true);
  if (entryCount === 0 || entryCount > MAX_XLSX_ENTRIES) {
    throw unsafeXlsx("XLSX ZIP entry count");
  }
  let offset = view.getUint32(endOffset + 16, true);
  let totalUncompressed = 0;
  const entries: ZipDirectoryEntry[] = [];
  for (let index = 0; index < entryCount; index += 1) {
    if (offset < 0 || offset + 46 > view.byteLength || view.getUint32(offset, true) !== 0x02014b50) {
      throw unsafeXlsx("XLSX ZIP directory");
    }
    const method = view.getUint16(offset + 10, true);
    const compressedSize = view.getUint32(offset + 20, true);
    const uncompressedSize = view.getUint32(offset + 24, true);
    if (uncompressedSize > MAX_XLSX_ENTRY_UNCOMPRESSED_BYTES) {
      throw unsafeXlsx("XLSX ZIP entry size");
    }
    totalUncompressed += uncompressedSize;
    if (totalUncompressed > MAX_XLSX_TOTAL_UNCOMPRESSED_BYTES) {
      throw unsafeXlsx("XLSX ZIP expansion size");
    }
    const nameLength = view.getUint16(offset + 28, true);
    const extraLength = view.getUint16(offset + 30, true);
    const commentLength = view.getUint16(offset + 32, true);
    const localHeaderOffset = view.getUint32(offset + 42, true);
    const nextOffset = offset + 46 + nameLength + extraLength + commentLength;
    if (nextOffset > view.byteLength) throw unsafeXlsx("XLSX ZIP directory");
    const name = bytes.subarray(offset + 46, offset + 46 + nameLength).toString("utf8");
    entries.push({ name, method, compressedSize, uncompressedSize, localHeaderOffset });
    offset = nextOffset;
  }
  const workbookBudget: XlsxWorkbookLoadBudget = {
    rowCount: 0,
    cellCount: 0,
    rowExtentCount: 0,
    cellExtentCount: 0,
  };
  for (const entry of entries) {
    const expanded = readZipEntryExpansion(bytes, entry);
    if (/^xl\/worksheets\/[^/]+\.xml$/i.test(entry.name)) {
      validateXlsxWorksheetXmlBounds(expanded, workbookBudget);
    }
  }
}

function hasZipRecordSignature(bytes: Buffer): boolean {
  if (bytes.length < 4) return false;
  const signature = bytes.readUInt32LE(0);
  return signature === 0x04034b50 ||
    signature === 0x02014b50 ||
    signature === 0x06054b50;
}

function looksLikeZipArchive(bytes: Buffer): boolean {
  if (!hasZipRecordSignature(bytes) || bytes.length < 22) return false;
  const view = new DataView(bytes.buffer, bytes.byteOffset, bytes.byteLength);
  const endOffset = findZipEndOrNull(view);
  if (endOffset === null) return false;
  const entryCount = view.getUint16(endOffset + 10, true);
  if (entryCount === 0) return view.getUint32(0, true) === 0x06054b50;
  const centralOffset = view.getUint32(endOffset + 16, true);
  return centralOffset >= 0 &&
    centralOffset + 46 <= view.byteLength &&
    view.getUint32(centralOffset, true) === 0x02014b50;
}

function readZipEntryExpansion(bytes: Buffer, entry: ZipDirectoryEntry): Buffer {
  const view = new DataView(bytes.buffer, bytes.byteOffset, bytes.byteLength);
  const localOffset = entry.localHeaderOffset;
  if (
    localOffset < 0 ||
    localOffset + 30 > view.byteLength ||
    view.getUint32(localOffset, true) !== 0x04034b50
  ) throw unsafeXlsx("XLSX ZIP entry");
  const nameLength = view.getUint16(localOffset + 26, true);
  const extraLength = view.getUint16(localOffset + 28, true);
  const dataStart = localOffset + 30 + nameLength + extraLength;
  const dataEnd = dataStart + entry.compressedSize;
  if (dataStart < 0 || dataEnd > bytes.length) throw unsafeXlsx("XLSX ZIP entry");
  const compressed = bytes.subarray(dataStart, dataEnd);
  if (entry.method === 0) {
    if (compressed.length !== entry.uncompressedSize) throw unsafeXlsx("XLSX ZIP entry size");
    return compressed;
  }
  if (entry.method !== 8) throw unsafeXlsx("XLSX ZIP compression");
  let inflated: Buffer;
  try {
    inflated = inflateRawSync(compressed, {
      maxOutputLength: Math.min(
        entry.uncompressedSize + 1,
        MAX_XLSX_ENTRY_UNCOMPRESSED_BYTES + 1,
      ),
    });
  } catch {
    throw unsafeXlsx("XLSX ZIP expanded size");
  }
  if (inflated.length !== entry.uncompressedSize) {
    throw unsafeXlsx("XLSX ZIP expanded size");
  }
  return inflated;
}

type XlsxWorkbookLoadBudget = {
  rowCount: number;
  cellCount: number;
  rowExtentCount: number;
  cellExtentCount: number;
};

function validateXlsxWorksheetXmlBounds(
  xml: Buffer,
  workbookBudget: XlsxWorkbookLoadBudget,
): void {
  let offset = 0;
  let rowCount = 0;
  let cellCount = 0;
  let mergedCellCount = 0;
  let cellsInRow = 0;
  let currentRowNumber = 0;
  let currentCellColumn = 0;
  let rowExtent = 0;
  const rowWidths = new Uint16Array(MAX_SOURCE_ROWS + 1);

  while (offset < xml.length) {
    const tagStart = xml.indexOf(0x3c, offset);
    if (tagStart === -1) break;
    const nonDocumentMarkupEnd = findXmlNonDocumentMarkupEnd(xml, tagStart);
    if (nonDocumentMarkupEnd !== null) {
      offset = nonDocumentMarkupEnd;
      continue;
    }
    const tag = readXmlStartTag(xml, tagStart);
    if (!tag) {
      offset = tagStart + 1;
      continue;
    }

    if (xmlLocalNameEquals(xml, tag, "row")) {
      rowCount += 1;
      workbookBudget.rowCount += 1;
      cellsInRow = 0;
      currentCellColumn = 0;
      if (
        rowCount > MAX_SOURCE_ROWS ||
        workbookBudget.rowCount > MAX_SOURCE_ROWS
      ) throw xlsxTableTooLarge();
      const rowReference = parsePositiveXmlAttribute(
        xml,
        tag.nameEnd,
        tag.tagEnd,
        "r",
      );
      if (rowReference !== null && rowReference > MAX_SOURCE_ROWS) {
        throw xlsxTableTooLarge();
      }
      currentRowNumber = rowReference ?? rowCount;
      rowExtent = Math.max(rowExtent, currentRowNumber);
      offset = tag.tagEnd + 1;
      continue;
    }

    if (xmlLocalNameEquals(xml, tag, "c")) {
      cellCount += 1;
      workbookBudget.cellCount += 1;
      cellsInRow += 1;
      if (
        cellCount > MAX_SOURCE_CELLS ||
        cellCount + mergedCellCount > MAX_SOURCE_CELLS ||
        workbookBudget.cellCount > MAX_SOURCE_CELLS ||
        cellsInRow > MAX_SOURCE_COLUMNS
      ) {
        throw xlsxTableTooLarge();
      }
      const reference = parseCellReferenceXmlAttribute(
        xml,
        tag.nameEnd,
        tag.tagEnd,
      );
      const referenceRow = reference?.row ?? currentRowNumber;
      currentCellColumn = reference?.column ?? currentCellColumn + 1;
      if (
        referenceRow < 1 ||
        currentCellColumn > MAX_SOURCE_COLUMNS ||
        (reference &&
          (reference.column > MAX_SOURCE_COLUMNS || reference.row > MAX_SOURCE_ROWS))
      ) {
        throw xlsxTableTooLarge();
      }
      rowExtent = Math.max(rowExtent, referenceRow);
      rowWidths[referenceRow] = Math.max(
        rowWidths[referenceRow] ?? 0,
        currentCellColumn,
      );
      offset = tag.tagEnd + 1;
      continue;
    }

    if (xmlLocalNameEquals(xml, tag, "mergeCell")) {
      const range = parseCellRangeXmlAttribute(
        xml,
        tag.nameEnd,
        tag.tagEnd,
      );
      if (range) {
        if (
          range.bottom > MAX_SOURCE_ROWS ||
          range.right > MAX_SOURCE_COLUMNS
        ) throw xlsxTableTooLarge();
        const area = (range.bottom - range.top + 1) *
          (range.right - range.left + 1);
        if (
          !Number.isSafeInteger(area) ||
          area > MAX_SOURCE_CELLS ||
          mergedCellCount > MAX_SOURCE_CELLS - area ||
          cellCount > MAX_SOURCE_CELLS - mergedCellCount - area ||
          workbookBudget.cellCount > MAX_SOURCE_CELLS - area
        ) throw xlsxTableTooLarge();
        mergedCellCount += area;
        workbookBudget.cellCount += area;
        rowExtent = Math.max(rowExtent, range.bottom);
        for (let row = range.top; row <= range.bottom; row += 1) {
          rowWidths[row] = Math.max(rowWidths[row] ?? 0, range.right);
        }
      }
      offset = tag.tagEnd + 1;
      continue;
    }

    if (xmlLocalNameEquals(xml, tag, "col")) {
      const min = parsePositiveXmlAttribute(
        xml,
        tag.nameEnd,
        tag.tagEnd,
        "min",
      );
      const max = parsePositiveXmlAttribute(
        xml,
        tag.nameEnd,
        tag.tagEnd,
        "max",
      );
      if (
        (min !== null && min > MAX_SOURCE_COLUMNS) ||
        (max !== null && max > MAX_SOURCE_COLUMNS)
      ) throw xlsxTableTooLarge();
      offset = tag.tagEnd + 1;
      continue;
    }

    offset = tag.tagEnd + 1;
  }

  workbookBudget.rowExtentCount += rowExtent;
  if (workbookBudget.rowExtentCount > MAX_SOURCE_ROWS) {
    throw xlsxTableTooLarge();
  }

  let cellExtentCount = 0;
  for (let row = 1; row <= rowExtent; row += 1) {
    cellExtentCount += rowWidths[row] ?? 0;
    if (
      cellExtentCount > MAX_SOURCE_CELLS ||
      workbookBudget.cellExtentCount > MAX_SOURCE_CELLS - cellExtentCount
    ) {
      throw xlsxTableTooLarge();
    }
  }
  workbookBudget.cellExtentCount += cellExtentCount;
}

function findXmlNonDocumentMarkupEnd(xml: Buffer, tagStart: number): number | null {
  if (xmlAsciiStartsWith(xml, tagStart, "<!--")) {
    return findRequiredXmlTerminator(xml, tagStart + 4, "-->");
  }
  if (xmlAsciiStartsWith(xml, tagStart, "<![CDATA[")) {
    return findRequiredXmlTerminator(xml, tagStart + 9, "]]>");
  }
  if (xmlAsciiStartsWith(xml, tagStart, "<?")) {
    return findRequiredXmlTerminator(xml, tagStart + 2, "?>");
  }
  return null;
}

function findRequiredXmlTerminator(
  xml: Buffer,
  start: number,
  terminator: string,
): number {
  const end = xml.indexOf(terminator, start, "ascii");
  if (end === -1) throw malformedXlsx();
  return end + terminator.length;
}

function xmlAsciiStartsWith(xml: Buffer, offset: number, expected: string): boolean {
  if (offset < 0 || offset + expected.length > xml.length) return false;
  for (let index = 0; index < expected.length; index += 1) {
    if (xml[offset + index] !== expected.charCodeAt(index)) return false;
  }
  return true;
}

type XmlStartTag = Readonly<{
  localNameStart: number;
  nameEnd: number;
  tagEnd: number;
}>;

function readXmlStartTag(xml: Buffer, tagStart: number): XmlStartTag | null {
  let index = tagStart + 1;
  const first = xml[index];
  if (
    first === undefined ||
    first === 0x2f ||
    first === 0x21 ||
    first === 0x3f
  ) return null;

  let localNameStart = index;
  const nameStart = index;
  while (index < xml.length && !xmlTagBoundary(xml[index])) {
    if (xml[index] === 0x3a) localNameStart = index + 1;
    index += 1;
  }
  if (index === nameStart || localNameStart >= index) return null;
  const tagEnd = findXmlStartTagEnd(xml, index);
  if (tagEnd === -1) throw malformedXlsx();
  return { localNameStart, nameEnd: index, tagEnd };
}

function findXmlStartTagEnd(xml: Buffer, start: number): number {
  let quote: number | null = null;
  for (let index = start; index < xml.length; index += 1) {
    const value = xml[index]!;
    if (quote !== null) {
      if (value === quote) quote = null;
      continue;
    }
    if (value === 0x22 || value === 0x27) {
      quote = value;
      continue;
    }
    if (value === 0x3e) return index;
  }
  return -1;
}

function xmlLocalNameEquals(xml: Buffer, tag: XmlStartTag, expected: string): boolean {
  if (tag.nameEnd - tag.localNameStart !== expected.length) return false;
  for (let index = 0; index < expected.length; index += 1) {
    if (xml[tag.localNameStart + index] !== expected.charCodeAt(index)) return false;
  }
  return true;
}

function xmlTagBoundary(value: number | undefined): boolean {
  return value === 0x20 ||
    value === 0x09 ||
    value === 0x0a ||
    value === 0x0d ||
    value === 0x2f ||
    value === 0x3e;
}

function parsePositiveXmlAttribute(
  xml: Buffer,
  start: number,
  end: number,
  attributeName: string,
): number | null {
  const range = findXmlAttributeRange(xml, start, end, attributeName);
  if (!range) return null;
  const decoded = decodeXmlAttributeAscii(xml, range.start, range.end, 64);
  if (decoded === null) throw malformedXlsx();
  const value = Number.parseInt(decoded, 10);
  if (!Number.isFinite(value) || value < 1) throw malformedXlsx();
  return Number.isSafeInteger(value) ? value : Number.MAX_SAFE_INTEGER;
}

function parseCellReferenceXmlAttribute(
  xml: Buffer,
  start: number,
  end: number,
): Readonly<{ column: number; row: number }> | null {
  const range = findXmlAttributeRange(xml, start, end, "r");
  if (!range) return null;
  const decoded = decodeXmlAttributeAscii(xml, range.start, range.end, 64);
  if (decoded === null) throw malformedXlsx();
  const reference = parseCellReferenceText(decoded);
  if (!reference) throw malformedXlsx();
  return reference;
}

function parseCellRangeXmlAttribute(
  xml: Buffer,
  start: number,
  end: number,
): Readonly<{
  top: number;
  left: number;
  bottom: number;
  right: number;
}> | null {
  const range = findXmlAttributeRange(xml, start, end, "ref");
  if (!range) throw malformedXlsx();
  const decoded = decodeXmlAttributeAscii(xml, range.start, range.end, 64);
  if (!decoded) throw malformedXlsx();
  const separator = decoded.indexOf(":");
  const secondSeparator = separator === -1
    ? -1
    : decoded.indexOf(":", separator + 1);
  const first = parseCellReferenceText(
    separator === -1 ? decoded : decoded.slice(0, separator),
  );
  const second = separator === -1
    ? first
    : parseCellReferenceText(decoded.slice(
      separator + 1,
      secondSeparator === -1 ? decoded.length : secondSeparator,
    ));
  if (!first || !second) throw malformedXlsx();
  return {
    top: Math.min(first.row, second.row),
    left: Math.min(first.column, second.column),
    bottom: Math.max(first.row, second.row),
    right: Math.max(first.column, second.column),
  };
}

function parseCellReferenceText(
  value: string,
): Readonly<{ column: number; row: number }> | null {
  const match = /^\$?([A-Za-z]+)\$?([1-9]\d*)$/.exec(value);
  if (!match) return null;
  let column = 0;
  for (const char of match[1]!) {
    const upper = char.toUpperCase().charCodeAt(0);
    column = column * 26 + (upper - 0x40);
    if (!Number.isSafeInteger(column)) return null;
  }
  const row = Number(match[2]);
  if (!Number.isSafeInteger(row) || row < 1) return null;
  return { column, row };
}

function decodeXmlAttributeAscii(
  xml: Buffer,
  start: number,
  end: number,
  maxCharacters: number,
): string | null {
  let result = "";
  let index = start;
  while (index < end) {
    if (result.length >= maxCharacters) return null;
    const character = readXmlAttributeAsciiCharacter(xml, index, end);
    if (!character) return null;
    result += String.fromCharCode(character.value);
    index = character.next;
  }
  return result;
}

function readXmlAttributeAsciiCharacter(
  xml: Buffer,
  index: number,
  end: number,
): Readonly<{ value: number; next: number }> | null {
  if (index >= end) return null;
  const literal = xml[index]!;
  if (literal !== 0x26) {
    return literal <= 0x7f ? { value: literal, next: index + 1 } : null;
  }

  const semicolon = xml.indexOf(0x3b, index + 1);
  if (semicolon === -1 || semicolon >= end) return null;
  const entityStart = index + 1;
  const entityEnd = semicolon;
  let value: number | null = null;

  if (xml[entityStart] === 0x23) {
    let cursor = entityStart + 1;
    let radix = 10;
    if (xml[cursor] === 0x78 || xml[cursor] === 0x58) {
      radix = 16;
      cursor += 1;
    }
    if (cursor >= entityEnd) return null;
    let decoded = 0;
    for (; cursor < entityEnd; cursor += 1) {
      const digit = xmlEntityDigit(xml[cursor]!, radix);
      if (digit === null) return null;
      decoded = decoded * radix + digit;
      if (decoded > 0x10ffff) return null;
    }
    value = decoded;
  } else if (xmlEntityEquals(xml, entityStart, entityEnd, "amp")) {
    value = 0x26;
  } else if (xmlEntityEquals(xml, entityStart, entityEnd, "lt")) {
    value = 0x3c;
  } else if (xmlEntityEquals(xml, entityStart, entityEnd, "gt")) {
    value = 0x3e;
  } else if (xmlEntityEquals(xml, entityStart, entityEnd, "quot")) {
    value = 0x22;
  } else if (xmlEntityEquals(xml, entityStart, entityEnd, "apos")) {
    value = 0x27;
  }

  if (value === null || value > 0x7f) return null;
  return { value, next: semicolon + 1 };
}

function xmlEntityDigit(value: number, radix: number): number | null {
  if (value >= 0x30 && value <= 0x39) return value - 0x30;
  if (radix === 16 && value >= 0x41 && value <= 0x46) return value - 0x41 + 10;
  if (radix === 16 && value >= 0x61 && value <= 0x66) return value - 0x61 + 10;
  return null;
}

function xmlEntityEquals(
  xml: Buffer,
  start: number,
  end: number,
  expected: string,
): boolean {
  if (end - start !== expected.length) return false;
  for (let index = 0; index < expected.length; index += 1) {
    if (xml[start + index] !== expected.charCodeAt(index)) return false;
  }
  return true;
}

function findXmlAttributeRange(
  xml: Buffer,
  start: number,
  end: number,
  attributeName: string,
): Readonly<{ start: number; end: number }> | null {
  let index = start;
  while (index < end) {
    while (index < end && xmlWhitespace(xml[index])) index += 1;
    if (index >= end || xml[index] === 0x2f) return null;

    const nameStart = index;
    while (
      index < end &&
      !xmlWhitespace(xml[index]) &&
      xml[index] !== 0x3d &&
      xml[index] !== 0x2f
    ) index += 1;
    const nameEnd = index;
    while (index < end && xmlWhitespace(xml[index])) index += 1;
    if (xml[index] !== 0x3d) {
      index = Math.max(index + 1, nameEnd + 1);
      continue;
    }
    index += 1;
    while (index < end && xmlWhitespace(xml[index])) index += 1;
    const quote = xml[index];
    if (quote !== 0x22 && quote !== 0x27) {
      index += 1;
      continue;
    }
    const valueStart = index + 1;
    const valueEnd = xml.indexOf(quote, valueStart);
    if (valueEnd === -1 || valueEnd > end) return null;
    if (xmlAsciiRangeEquals(xml, nameStart, nameEnd, attributeName)) {
      return { start: valueStart, end: valueEnd };
    }
    index = valueEnd + 1;
  }
  return null;
}

function xmlAsciiRangeEquals(
  xml: Buffer,
  start: number,
  end: number,
  expected: string,
): boolean {
  if (end - start !== expected.length) return false;
  for (let index = 0; index < expected.length; index += 1) {
    if (xml[start + index] !== expected.charCodeAt(index)) return false;
  }
  return true;
}

function xmlWhitespace(value: number | undefined): boolean {
  return value === 0x20 || value === 0x09 || value === 0x0a || value === 0x0d;
}

function xlsxTableTooLarge(): UnsupportedImportFile {
  return new UnsupportedImportFile(
    "import_snapshot.table_too_large",
    "The workbook table exceeds the bounded row, column, or cell limit.",
  );
}

function malformedXlsx(): UnsupportedImportFile {
  return new UnsupportedImportFile(
    "import_snapshot.malformed_xlsx",
    "The XLSX workbook could not be read.",
  );
}

function findZipEnd(view: DataView): number {
  const offset = findZipEndOrNull(view);
  if (offset !== null) return offset;
  throw unsafeXlsx("XLSX ZIP file");
}

function xlsxBytesForExcelJs(bytes: Buffer): Buffer {
  const view = new DataView(bytes.buffer, bytes.byteOffset, bytes.byteLength);
  const endOffset = findZipEnd(view);
  const commentLength = view.getUint16(endOffset + 20, true);
  if (commentLength === 0) return bytes;
  const normalized = Buffer.from(bytes.subarray(0, endOffset + 22));
  normalized.writeUInt16LE(0, endOffset + 20);
  return normalized;
}

function findZipEndOrNull(view: DataView): number | null {
  if (view.byteLength < 22) return null;
  const minimumOffset = Math.max(0, view.byteLength - 65_557);
  for (let offset = view.byteLength - 22; offset >= minimumOffset; offset -= 1) {
    if (view.getUint32(offset, true) !== 0x06054b50) continue;
    const diskNumber = view.getUint16(offset + 4, true);
    const centralDirectoryDisk = view.getUint16(offset + 6, true);
    const diskEntryCount = view.getUint16(offset + 8, true);
    const entryCount = view.getUint16(offset + 10, true);
    const centralDirectorySize = view.getUint32(offset + 12, true);
    const centralDirectoryOffset = view.getUint32(offset + 16, true);
    const commentLength = view.getUint16(offset + 20, true);
    if (
      diskNumber !== 0 ||
      centralDirectoryDisk !== 0 ||
      diskEntryCount !== entryCount ||
      offset + 22 + commentLength !== view.byteLength ||
      centralDirectoryOffset > offset ||
      centralDirectorySize > offset - centralDirectoryOffset
    ) continue;
    return offset;
  }
  return null;
}

function unsafeXlsx(detail: string): UnsupportedImportFile {
  return new UnsupportedImportFile(
    "import_snapshot.unsafe_xlsx",
    `Unsafe ${detail}.`,
  );
}
