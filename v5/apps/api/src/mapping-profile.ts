import { randomUUID } from "node:crypto";
import type { FastifyInstance } from "fastify";

const ALLOWED_TARGET_SCHEMA = [
  "display_name",
  "item_code",
  "barcode",
  "brand",
  "category",
  "pack_size",
  "unit",
  "mrp_paise",
  "selling_price_paise",
  "stock_quantity",
  "tax_hints",
  "active_marker",
  "image_reference",
] as const;

type MappingTargetField = (typeof ALLOWED_TARGET_SCHEMA)[number];
type ValueShape = "empty" | "integer-like" | "decimal-like" | "barcode-like" | "text" | "mixed";

type MappingProfileProposalRequest = Readonly<{
  aiSampleDisclosureAcknowledged?: unknown;
  sheetName?: unknown;
  headerRowNumber?: unknown;
  headers?: unknown;
  rows?: unknown;
}>;

type MappingProfileParams = Readonly<{
  storeId: string;
  outletId: string;
}>;

type ColumnEvidence = Readonly<{
  sourceHeader: string;
  examples: readonly string[];
  populatedCount: number;
  uniqueCount: number;
  valueShape: ValueShape;
}>;

type DeterministicMapping = Readonly<{
  sourceHeader: string;
  targetField: MappingTargetField | null;
  confidence: number;
  explanation: string;
}>;

type ProviderMapping = Readonly<{
  sourceHeader: string;
  targetField: MappingTargetField | null;
  confidence: number;
  explanation: string;
}>;

type ProposalRecord = Readonly<{
  proposalId: string;
  storeId: string;
  outletId: string;
  headers: readonly string[];
  deterministicMappings: readonly DeterministicMapping[];
}>;

type ParsedProposalInput = Readonly<{
  sheetName: string;
  headerRowNumber: number;
  headers: readonly string[];
  rows: readonly (readonly string[])[];
}>;

const HEADER_ALIASES = new Map<string, MappingTargetField>([
  ["itmcode", "item_code"],
  ["itemcode", "item_code"],
  ["productcode", "item_code"],
  ["sku", "item_code"],
  ["itmdesc", "display_name"],
  ["itemdesc", "display_name"],
  ["itemdescription", "display_name"],
  ["itemname", "display_name"],
  ["productname", "display_name"],
  ["name", "display_name"],
  ["nrprice", "selling_price_paise"],
  ["sellingprice", "selling_price_paise"],
  ["saleprice", "selling_price_paise"],
  ["maxprice", "mrp_paise"],
  ["mrp", "mrp_paise"],
  ["balqty", "stock_quantity"],
  ["balanceqty", "stock_quantity"],
  ["closingstock", "stock_quantity"],
  ["stockquantity", "stock_quantity"],
  ["stock", "stock_quantity"],
  ["grpcode", "category"],
  ["group", "category"],
  ["category", "category"],
  ["barcode", "barcode"],
  ["ean", "barcode"],
  ["gtin", "barcode"],
  ["brand", "brand"],
  ["packsize", "pack_size"],
  ["unit", "unit"],
  ["uom", "unit"],
]);

const NUMERIC_TARGETS = new Set<MappingTargetField>([
  "mrp_paise",
  "selling_price_paise",
  "stock_quantity",
]);

export function registerMappingProfileRoutes(app: FastifyInstance): void {
  const proposals = new Map<string, ProposalRecord>();

  app.post<{ Params: MappingProfileParams; Body: MappingProfileProposalRequest }>(
    "/api/v1/stores/:storeId/outlets/:outletId/operator/mapping-profile-proposals",
    async (request, reply) => {
      if (request.body?.aiSampleDisclosureAcknowledged !== true) {
        return reply.code(400).send({
          code: "mapping.ai_disclosure_required",
          title: "Review the AI-assisted setup disclosure before continuing.",
        });
      }

      const parsed = parseProposalInput(request.body);
      if (!parsed) {
        return reply.code(400).send({
          code: "mapping.invalid_sample",
          title: "Choose a valid inventory table before reviewing its mapping.",
        });
      }

      const duplicate = duplicateNormalizedHeader(parsed.headers);
      if (duplicate) {
        return reply.code(422).send({
          code: "mapping.duplicate_normalized_header",
          title: `Two source columns normalize to the same name (${duplicate}). Choose distinct columns before continuing.`,
        });
      }

      const evidence = parsed.headers.map((sourceHeader, columnIndex) =>
        columnEvidence(sourceHeader, columnIndex, parsed.rows),
      );
      const deterministicMappings = evidence.map(deterministicMapping);

      let providerMappings: readonly ProviderMapping[];
      try {
        providerMappings = await reviewWithGemini({
          sheetMetadata: {
            sheetName: parsed.sheetName,
            headerRowNumber: parsed.headerRowNumber,
          },
          headers: parsed.headers,
          representativeRows: representativeRows(parsed.headers, parsed.rows),
          columnStats: evidence,
          deterministicProposal: deterministicMappings,
          allowedTargetSchema: ALLOWED_TARGET_SCHEMA,
        });
      } catch (error) {
        const problem = providerProblem(error);
        return reply.code(problem.statusCode).send({ code: problem.code, title: problem.title });
      }

      const providerByHeader = new Map(providerMappings.map((mapping) => [mapping.sourceHeader, mapping]));
      const mappingRows = evidence.map((column, index) => {
        const deterministic = deterministicMappings[index];
        if (!deterministic) throw new Error("mapping evidence lost alignment");
        const provider = providerByHeader.get(column.sourceHeader);
        return {
          sourceHeader: column.sourceHeader,
          examples: column.examples,
          valueShape: column.valueShape,
          populatedCount: column.populatedCount,
          uniqueCount: column.uniqueCount,
          suggestedField: deterministic.targetField,
          confidence: deterministic.confidence,
          explanation: deterministic.explanation,
          providerSuggestedField: provider?.targetField ?? null,
          providerExplanation: provider?.explanation ?? null,
          providerConfidence: provider?.confidence ?? null,
          needsReview:
            deterministic.targetField === null ||
            (provider !== undefined && provider.targetField !== deterministic.targetField),
          canIgnore: true,
        };
      });

      const itemCodeEvidence = evidence.find((column, index) => {
        const deterministic = deterministicMappings[index];
        return deterministic?.targetField === "item_code" &&
          column.populatedCount > 0 &&
          column.uniqueCount === column.populatedCount;
      });

      const proposalId = randomUUID();
      proposals.set(proposalId, {
        proposalId,
        storeId: request.params.storeId,
        outletId: request.params.outletId,
        headers: parsed.headers,
        deterministicMappings,
      });

      return reply.code(201).send({
        proposalId,
        mappingRows,
        sourceProductIdentity: {
          recommendedSourceHeader: itemCodeEvidence?.sourceHeader ?? null,
          recommendation: itemCodeEvidence ? "Recommended: Item Code" : "Choose a stable product identifier",
          explanation: "Zapna uses this to recognize the same product the next time you upload inventory.",
          example: itemCodeEvidence
            ? `If Coca-Cola has item code ${itemCodeEvidence.examples[0] ?? "100482"} every time your software exports it, choose Item Code.`
            : "Choose a column whose value stays the same for the same sellable product across exports.",
        },
      });
    },
  );
}

function parseProposalInput(input: MappingProfileProposalRequest): ParsedProposalInput | null {
  if (typeof input.sheetName !== "string" || input.sheetName.trim().length === 0) return null;
  if (!Number.isInteger(input.headerRowNumber) || Number(input.headerRowNumber) < 1) return null;
  if (!Array.isArray(input.headers) || input.headers.length === 0 || input.headers.length > 128) return null;
  if (!input.headers.every((header) => typeof header === "string" && header.trim().length > 0)) return null;
  if (!Array.isArray(input.rows) || input.rows.length === 0) return null;

  const headers = input.headers.map((header) => String(header).trim());
  const rows: string[][] = [];
  for (const rawRow of input.rows) {
    if (!Array.isArray(rawRow) || rawRow.length > headers.length) return null;
    const row: string[] = [];
    for (let columnIndex = 0; columnIndex < headers.length; columnIndex += 1) {
      const rawValue = rawRow[columnIndex];
      if (rawValue === undefined || rawValue === null) row.push("");
      else if (typeof rawValue === "string" || typeof rawValue === "number" || typeof rawValue === "boolean") {
        row.push(String(rawValue).trim());
      } else return null;
    }
    rows.push(row);
  }

  return {
    sheetName: input.sheetName.trim(),
    headerRowNumber: Number(input.headerRowNumber),
    headers,
    rows,
  };
}

function normalizeHeader(header: string): string {
  return header.trim().toLowerCase().replace(/[^a-z0-9]+/g, "");
}

function duplicateNormalizedHeader(headers: readonly string[]): string | null {
  const seen = new Map<string, string>();
  for (const header of headers) {
    const normalized = normalizeHeader(header);
    const first = seen.get(normalized);
    if (first) return first;
    seen.set(normalized, header);
  }
  return null;
}

function columnEvidence(
  sourceHeader: string,
  columnIndex: number,
  rows: readonly (readonly string[])[],
): ColumnEvidence {
  const populated = rows
    .map((row) => row[columnIndex]?.trim() ?? "")
    .filter((value) => value.length > 0);
  const examples = [...new Set(populated)].slice(0, 3);
  return {
    sourceHeader,
    examples,
    populatedCount: populated.length,
    uniqueCount: new Set(populated).size,
    valueShape: classifyValueShape(populated),
  };
}

function classifyValueShape(values: readonly string[]): ValueShape {
  if (values.length === 0) return "empty";
  if (values.every((value) => /^\d{8,14}$/.test(value))) return "barcode-like";
  if (values.every((value) => /^[+-]?\d+$/.test(value))) return "integer-like";
  if (values.every((value) => /^[+-]?(?:\d+\.\d+|\d+)$/.test(value))) return "decimal-like";
  if (values.every((value) => /[A-Za-z]/.test(value))) return "text";
  return "mixed";
}

function deterministicMapping(evidence: ColumnEvidence): DeterministicMapping {
  const normalized = normalizeHeader(evidence.sourceHeader);
  const targetField = HEADER_ALIASES.get(normalized) ?? null;

  if (normalized === "rate") {
    return {
      sourceHeader: evidence.sourceHeader,
      targetField: null,
      confidence: 0,
      explanation: "RATE is ambiguous; choose what this column means after reviewing its examples.",
    };
  }

  if (!targetField) {
    return {
      sourceHeader: evidence.sourceHeader,
      targetField: null,
      confidence: 0,
      explanation: "No safe automatic meaning was found for this column. You can map it or ignore it.",
    };
  }

  if (NUMERIC_TARGETS.has(targetField) && !isNumericShape(evidence.valueShape)) {
    return {
      sourceHeader: evidence.sourceHeader,
      targetField: null,
      confidence: 0.35,
      explanation: "The header suggests a numeric field, but the sample values do not consistently look numeric.",
    };
  }

  if (targetField === "barcode" && evidence.valueShape !== "barcode-like") {
    return {
      sourceHeader: evidence.sourceHeader,
      targetField: null,
      confidence: 0.35,
      explanation: "The header suggests a barcode, but the sample values do not consistently look barcode-like.",
    };
  }

  return {
    sourceHeader: evidence.sourceHeader,
    targetField,
    confidence: 0.98,
    explanation: mappingExplanation(targetField, evidence),
  };
}

function mappingExplanation(targetField: MappingTargetField, evidence: ColumnEvidence): string {
  const evidenceText = `${evidence.populatedCount} populated sample value${evidence.populatedCount === 1 ? "" : "s"} look ${evidence.valueShape}`;
  switch (targetField) {
    case "item_code": return `The header matches an item code and ${evidenceText}.`;
    case "display_name": return `The header matches a product name and ${evidenceText}.`;
    case "selling_price_paise": return `The header matches the selling price and ${evidenceText}.`;
    case "mrp_paise": return `The header matches MRP and ${evidenceText}.`;
    case "stock_quantity": return `The header matches current stock and ${evidenceText}.`;
    case "category": return `The header matches a source category and ${evidenceText}.`;
    case "barcode": return `The header matches a barcode and ${evidenceText}.`;
    default: return `The header and sample values support ${targetField.replaceAll("_", " ")}.`;
  }
}

function isNumericShape(shape: ValueShape): boolean {
  return shape === "integer-like" || shape === "decimal-like";
}

function representativeRows(
  headers: readonly string[],
  rows: readonly (readonly string[])[],
): readonly Readonly<Record<string, string>>[] {
  return rows.slice(0, 5).map((row) => Object.fromEntries(
    headers.map((header, columnIndex) => [header, row[columnIndex] ?? ""]),
  ));
}

async function reviewWithGemini(providerInput: Readonly<Record<string, unknown>>): Promise<readonly ProviderMapping[]> {
  const apiKey = process.env.GEMINI_API_KEY?.trim();
  const model = process.env.GEMINI_MODEL?.trim();
  if (!apiKey || !model) {
    throw new MappingProviderError(
      503,
      "mapping.provider_unconfigured",
      "AI-assisted mapping review is not configured.",
    );
  }

  const response = await fetch(
    `https://generativelanguage.googleapis.com/v1beta/models/${encodeURIComponent(model)}:generateContent`,
    {
      method: "POST",
      headers: {
        "content-type": "application/json",
        "x-goog-api-key": apiKey,
      },
      body: JSON.stringify({
        systemInstruction: {
          parts: [{
            text: "Independently review the deterministic supermarket inventory column mapping. Return JSON with mappings [{sourceHeader,targetField,confidence,explanation}] and uncertainties. Use only the supplied allowed target schema. Do not invent source columns.",
          }],
        },
        contents: [{
          role: "user",
          parts: [{ text: JSON.stringify(providerInput) }],
        }],
        generationConfig: {
          responseMimeType: "application/json",
        },
      }),
    },
  );

  if (!response.ok) {
    throw new MappingProviderError(
      502,
      "mapping.provider_failed",
      "AI-assisted mapping review did not complete.",
    );
  }

  const responseBody = await response.json() as unknown;
  const text = geminiText(responseBody);
  if (!text) {
    throw new MappingProviderError(
      502,
      "mapping.provider_invalid_response",
      "AI-assisted mapping review returned an invalid response.",
    );
  }

  return parseProviderMappings(text, providerInput);
}

function geminiText(input: unknown): string | null {
  if (!isRecord(input) || !Array.isArray(input.candidates)) return null;
  const candidate = input.candidates[0];
  if (!isRecord(candidate) || !isRecord(candidate.content) || !Array.isArray(candidate.content.parts)) return null;
  const part = candidate.content.parts[0];
  return isRecord(part) && typeof part.text === "string" ? part.text : null;
}

function parseProviderMappings(text: string, providerInput: Readonly<Record<string, unknown>>): readonly ProviderMapping[] {
  let parsed: unknown;
  try {
    parsed = JSON.parse(text) as unknown;
  } catch {
    throw new MappingProviderError(
      502,
      "mapping.provider_invalid_response",
      "AI-assisted mapping review returned invalid JSON.",
    );
  }
  if (!isRecord(parsed) || !Array.isArray(parsed.mappings)) {
    throw new MappingProviderError(
      502,
      "mapping.provider_invalid_response",
      "AI-assisted mapping review returned an invalid mapping list.",
    );
  }

  const headers = Array.isArray(providerInput.headers)
    ? new Set(providerInput.headers.filter((value): value is string => typeof value === "string"))
    : new Set<string>();
  const allowedTargets = new Set<string>(ALLOWED_TARGET_SCHEMA);
  const seen = new Set<string>();
  const result: ProviderMapping[] = [];

  for (const rawMapping of parsed.mappings) {
    if (!isRecord(rawMapping) ||
      typeof rawMapping.sourceHeader !== "string" ||
      !headers.has(rawMapping.sourceHeader) ||
      seen.has(rawMapping.sourceHeader) ||
      (rawMapping.targetField !== null &&
        (typeof rawMapping.targetField !== "string" || !allowedTargets.has(rawMapping.targetField))) ||
      typeof rawMapping.confidence !== "number" ||
      !Number.isFinite(rawMapping.confidence) ||
      rawMapping.confidence < 0 ||
      rawMapping.confidence > 1 ||
      typeof rawMapping.explanation !== "string" ||
      rawMapping.explanation.trim().length === 0) {
      throw new MappingProviderError(
        502,
        "mapping.provider_invalid_response",
        "AI-assisted mapping review returned an unsupported mapping.",
      );
    }
    seen.add(rawMapping.sourceHeader);
    result.push({
      sourceHeader: rawMapping.sourceHeader,
      targetField: rawMapping.targetField as MappingTargetField | null,
      confidence: rawMapping.confidence,
      explanation: rawMapping.explanation.trim(),
    });
  }
  return result;
}

function providerProblem(error: unknown): Readonly<{ statusCode: 502 | 503; code: string; title: string }> {
  if (error instanceof MappingProviderError) {
    return { statusCode: error.statusCode, code: error.code, title: error.message };
  }
  return {
    statusCode: 502,
    code: "mapping.provider_failed",
    title: "AI-assisted mapping review did not complete.",
  };
}

class MappingProviderError extends Error {
  constructor(
    readonly statusCode: 502 | 503,
    readonly code: string,
    message: string,
  ) {
    super(message);
  }
}

function isRecord(input: unknown): input is Record<string, unknown> {
  return typeof input === "object" && input !== null && !Array.isArray(input);
}
