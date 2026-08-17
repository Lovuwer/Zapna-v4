import { randomBytes, randomUUID } from "node:crypto";
import { readFile } from "node:fs/promises";
import path from "node:path";
import { GoldenHTTPClient } from "./http.mjs";
import { readMaskedOTP, requireMaskedOTPInput } from "./prompt.mjs";
import { sha256 } from "./redaction.mjs";

export function createOperations(context) {
  const clients = new Map();
  const client = (actor) => {
    if (!clients.has(actor)) {
      clients.set(actor, new GoldenHTTPClient({
        origin: context.config.api_origin,
        secretStore: context.secrets,
        actor,
        dispatcher: context.dispatcher,
      }));
    }
    return clients.get(actor);
  };
  const operations = {
    "candidate-runtime": () => candidateRuntime(context, client("owner")),
    "owner-bootstrap": () => ownerBootstrap(context, client),
    "store-outlet-configuration": () => configureStore(context, client("owner")),
    "staff-provisioning": () => provisionStaff(context, client),
    "workbook-upload-scan": () => uploadWorkbook(context, client("owner")),
    "catalog-parse-map": () => parseAndMap(context, client("owner")),
    "catalog-review-publish": () => reviewAndPublish(context, client("owner")),
    "image-catalog-visibility": () => publishImages(context, client),
    "customer-session": () => customerSession(context, client),
    "customer-address": () => customerAddress(context, client("customer")),
    "customer-browse-cart": () =>
      customerBrowseCart(context, client("customer"), client("owner")),
    "cod-order-admission": () => admitCODOrder(context, client("customer")),
    "operator-order-observation": () => observeOrder(context, client("owner")),
    "picker-fulfilment": () =>
      pickerFulfilment(
        context,
        client("picker"),
        client("customer"),
        client("owner"),
      ),
    "rider-delivery": () => riderDelivery(context, client("rider")),
    "customer-final-status": () => customerFinalStatus(context, client("customer")),
  };
  return operations;
}

async function candidateRuntime(context) {
  const lifecycle = await context.worker.ensureRunning();
  const deployment = context.config.deployment;
  const openbao = await context.worker.ensureOpenBaoUnsealed(deployment);
  let probe;
  try {
    probe = await context.worker.probeRuntime(deployment, context.run.runtime_identity);
  } catch (error) {
    if (!deployment.rebind_core) throw error;
    await context.worker.rebindCore(deployment);
    probe = await context.worker.probeRuntime(deployment, context.run.runtime_identity);
  }
  const healthURL = new URL(deployment.health_path ?? "/health", context.config.api_origin);
  const health = await fetch(healthURL, { redirect: "error", dispatcher: context.dispatcher });
  if (!health.ok) throw new Error(`Core health returned HTTP ${health.status}`);
  return {
    checks: {
      worker: lifecycle.status,
      worker_started_by_runner: lifecycle.started,
      openbao_unsealed: openbao.unsealed,
      openbao_restored_by_runner: openbao.was_sealed,
      core_health: probe.health,
      runtime_identity: context.run.runtime_identity.digest,
    },
  };
}

async function ownerBootstrap(context, client) {
  const existing = context.run.identifiers;
  if (
    existing.owner_actor_id
    && existing.tenant_id
    && existing.store_id
    && existing.outlet_id
    && await context.secrets.has("owner.cookie")
    && await context.secrets.has("owner.device-proof")
  ) {
    const workspace = await operatorWorkspace(client("owner"));
    assertEqual(workspace.actor_id, existing.owner_actor_id, "owner actor");
    assertEqual(workspace.tenant_id, existing.tenant_id, "owner tenant");
    assertEqual(workspace.store_id, existing.store_id, "owner store");
    assertEqual(workspace.outlet_id, existing.outlet_id, "owner outlet");
    return {
      identifiers: {
        owner_actor_id: workspace.actor_id,
        tenant_id: workspace.tenant_id,
        store_id: workspace.store_id,
        outlet_id: workspace.outlet_id,
      },
      checks: { state: "resumed", workspace_status: workspace.status },
    };
  }

  const secretFiles = context.config.secret_files ?? {};
  const inviteSecret = await context.secrets.readPath(required(secretFiles.owner_invite_secret, "owner invite secret file"));
  const phone = await context.secrets.readPath(required(secretFiles.owner_phone_e164, "owner phone file"));
  const owner = client("owner");
  const started = await sendOTPWhenInputReady(context, () =>
    owner.request("POST", "/v1/owner/signup/start", {
      body: {
        invite_secret: inviteSecret,
        owner_phone_e164: phone,
        client_surface: "operator_web",
      },
    }));
  const signupOTP = await otp(context);
  const completed = await owner.request("POST", "/v1/owner/signup/complete", {
    body: {
      invite_secret: inviteSecret,
      owner_phone_e164: phone,
      signup_attempt_id: started.data.signup_attempt_id,
      otp_challenge_id: started.data.otp_challenge_id,
      otp_code: signupOTP,
      client_surface: "operator_web",
    },
  });
  if (completed.data.state !== "bootstrapped") throw new Error("owner signup did not reach bootstrapped");
  const session = await login(context, owner, "owner", "operator_web", phone, false);
  assertEqual(session.actor_id, completed.data.owner_actor_id, "owner session actor");
  assertEqual(session.tenant_id, completed.data.tenant_id, "owner session tenant");
  const workspace = await operatorWorkspace(owner);
  return {
    identifiers: {
      signup_attempt_id: completed.data.signup_attempt_id,
      owner_actor_id: completed.data.owner_actor_id,
      tenant_id: completed.data.tenant_id,
      store_id: completed.data.store_id,
      outlet_id: workspace.outlet_id,
    },
    checks: { state: completed.data.state, workspace_status: workspace.status },
  };
}

async function configureStore(context, client) {
  const inputs = requiredObject(context.config.inputs?.store, "config.inputs.store");
  const scope = scopeHeaders(context.run);
  const workspace = await operatorWorkspace(client);
  let currentSettings;
  try {
    currentSettings = (await client.request("GET", "/v1/operator/store-settings", { headers: scope, idempotent: false })).data;
  } catch (error) {
    if (error.status !== 404) throw error;
    currentSettings = { version: 0, configured: false };
  }
  const settings = currentSettings.configured
    ? currentSettings
    : (await client.request("PUT", "/v1/operator/store-settings", {
      headers: scope,
      body: { ...inputs.settings, expected_version: currentSettings.version ?? 0 },
    })).data;

  let currentPolicy;
  try {
    currentPolicy = (await client.request("GET", "/v1/operator/serviceability/policy", { headers: scope, idempotent: false })).data;
  } catch (error) {
    if (error.status !== 404) throw error;
    currentPolicy = { version: 0 };
  }
  const policy = currentPolicy.version > 0
    ? currentPolicy
    : (await client.request("PUT", "/v1/operator/serviceability/policy", {
      body: { ...inputs.serviceability, expected_version: currentPolicy.version ?? 0 },
    })).data;

  const commercialCurrent = (await client.request("GET", "/v1/operator/commercial-configuration", {
    headers: scope,
    idempotent: false,
  })).data;
  const commercial = commercialCurrent.configured
    ? commercialCurrent
    : (await client.request("POST", "/v1/operator/commercial-configuration/activations", {
      headers: await optionalStepUpHeader(context, scope),
      body: { ...inputs.commercial, expected_version: commercialCurrent.version ?? 0 },
    })).data;

  const templatePage = (await client.request("GET", "/v1/operator/fulfilment-window-templates", {
    headers: scope,
    idempotent: false,
  })).data;
  const templates = Array.isArray(templatePage) ? templatePage : templatePage?.templates ?? [];
  let template = templates[0];
  if (!template) {
    template = (await client.request("POST", "/v1/operator/fulfilment-window-templates", {
      headers: scope,
      body: { ...inputs.fulfilment_template, expected_version: 0 },
    })).data.template;
  }
  return {
    identifiers: {
      store_id: workspace.store_id,
      outlet_id: workspace.outlet_id,
      store_settings_version: settings.version,
      serviceability_version: policy.version,
      commercial_version: commercial.version,
      fulfilment_template_id: template.template_id,
      fulfilment_template_version: template.version,
    },
    checks: {
      settings_configured: settings.configured,
      time_zone: settings.time_zone,
      policy_radius_meters: policy.delivery_radius_meters,
      commercial_configured: true,
      fulfilment_mode: template.mode,
    },
  };
}

async function provisionStaff(context, client) {
  const deployment = context.config.deployment;
  const staff = requiredObject(context.config.staff, "config.staff");
  const picker = context.run.identifiers.picker_actor_id
    ? {
      actor_id: context.run.identifiers.picker_actor_id,
      tenant_id: context.run.identifiers.tenant_id,
      store_id: context.run.identifiers.store_id,
      outlet_id: context.run.identifiers.outlet_id,
      role: "picker",
      state: "resumed",
    }
    : await context.worker.provisionStaff(deployment, required(staff.remote_picker_input_file, "picker input"));
  const rider = context.run.identifiers.rider_actor_id
    ? {
      actor_id: context.run.identifiers.rider_actor_id,
      tenant_id: context.run.identifiers.tenant_id,
      store_id: context.run.identifiers.store_id,
      outlet_id: context.run.identifiers.outlet_id,
      role: "rider",
      state: "resumed",
    }
    : await context.worker.provisionStaff(deployment, required(staff.remote_rider_input_file, "rider input"));
  const pickerPhone = await context.secrets.readPath(required(context.config.secret_files?.picker_phone_e164, "picker phone file"));
  const riderPhone = await context.secrets.readPath(required(context.config.secret_files?.rider_phone_e164, "rider phone file"));
  const pickerSession = await login(context, client("picker"), "picker", "picker_app", pickerPhone, false);
  const riderSession = await login(context, client("rider"), "rider", "rider_app", riderPhone, false);
  assertEqual(pickerSession.actor_id, picker.actor_id, "picker actor");
  assertEqual(riderSession.actor_id, rider.actor_id, "rider actor");
  return {
    identifiers: { picker_actor_id: picker.actor_id, rider_actor_id: rider.actor_id },
    checks: { picker_state: picker.state, rider_state: rider.state },
  };
}

async function uploadWorkbook(context, client) {
  const workbook = required(context.config.secret_files?.workbook, "workbook file");
  const bytes = await readFile(workbook);
  if (bytes.length === 0 || bytes.length > 15 * 1024 * 1024) throw new Error("workbook must be between 1 byte and 15 MiB");
  const digest = sha256(bytes);
  const headers = scopeHeaders(context.run);
  const created = await client.request("POST", "/v1/uploads/stock-sheets", {
    headers,
    body: {
      original_filename: path.basename(workbook),
      content_type: "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
      size_bytes: bytes.length,
      sha256: digest,
    },
  });
  await transferUpload(context, created.data.transfer, bytes, path.basename(workbook));
  await client.request("POST", `/v1/uploads/${created.data.upload_id}/finalize`, { headers, body: {} });
  const ready = await client.poll(
    `/v1/uploads/${created.data.upload_id}`,
    (data) => data.state === "ready" && data.scan_state === "clean" && data.processing_state === "complete",
    { headers, timeoutMs: context.config.timeouts?.upload_ms ?? 600_000 },
  );
  assertEqual(ready.data.sha256, digest, "workbook digest");
  return {
    identifiers: { upload_id: created.data.upload_id, workbook_sha256: `sha256:${digest}`, workbook_size_bytes: bytes.length },
    checks: { scan_state: ready.data.scan_state, processing_state: ready.data.processing_state },
  };
}

async function parseAndMap(context, client) {
  const headers = scopeHeaders(context.run);
  const created = await client.request("POST", "/v1/imports/parse-runs", {
    headers,
    body: {
      upload_id: context.run.identifiers.upload_id,
      store_id: context.run.identifiers.store_id,
      outlet_id: context.run.identifiers.outlet_id,
    },
  });
  const parsed = await client.poll(
    `/v1/imports/parse-runs/${created.data.parse_run_id}`,
    (data) => terminalSuccess(data.state),
    { headers, timeoutMs: context.config.timeouts?.parse_ms ?? 600_000 },
  );
  const mapping = await client.request("POST", "/v1/mapping/runs", {
    headers,
    body: {
      parse_run_id: created.data.parse_run_id,
      mode: context.config.inputs?.mapping_mode ?? "deterministic_only",
    },
  });
  const mapped = await client.poll(
    `/v1/mapping/runs/${mapping.data.mapping_run_id}`,
    (data) => terminalSuccess(data.state),
    { headers, timeoutMs: context.config.timeouts?.mapping_ms ?? 600_000 },
  );
  const profile = await reviewAndActivateMappingProfile(
    context,
    client,
    mapping.data.mapping_run_id,
    mapped.data.import_kind,
    headers,
  );
  const importRunID = randomUUID();
  const catalog = await client.request("POST", "/v1/catalog-import/runs", {
    headers,
    body: {
      import_run_id: importRunID,
      parse_run_id: created.data.parse_run_id,
      parse_run_version: parsed.data.version,
      stock_mutation_mode: context.config.inputs?.stock_mutation_mode ?? "apply_stock",
      mapping_profile: {
        profile_id: profile.mapping_profile_id,
        version: profile.profile_version,
      },
    },
  });
  const rows = await readTrustedCatalogValidationRows(
    client,
    created.data.parse_run_id,
    headers,
    {
      importKind: profile.import_kind,
      fieldMap: profile.field_map,
    },
  );
  const validated = await client.request("POST", `/v1/catalog-import/runs/${importRunID}/validate`, {
    headers,
    maxBytes: 8 * 1024 * 1024,
    body: {
      expected_run_version: catalog.data.version,
      parse_run_id: created.data.parse_run_id,
      parse_run_version: parsed.data.version,
      stock_mutation_mode: context.config.inputs?.stock_mutation_mode ?? "apply_stock",
      rows,
      mapping_profile: {
        profile_id: profile.mapping_profile_id,
        version: profile.profile_version,
      },
    },
  });
  return {
    identifiers: {
      parse_run_id: created.data.parse_run_id,
      parse_run_version: parsed.data.version,
      mapping_run_id: mapping.data.mapping_run_id,
      import_run_id: importRunID,
      import_run_version: validated.data.version,
      preview_hash: validated.data.preview_hash,
      mapping_profile_id: profile.mapping_profile_id,
      mapping_profile_version: profile.profile_version,
    },
    checks: {
      parse_state: parsed.data.state,
      mapping_state: mapped.data.state,
      staged_rows: parsed.data.row_count_staged,
      parser_errors: parsed.data.row_count_error,
    },
  };
}

async function reviewAndPublish(context, client) {
  const headers = scopeHeaders(context.run);
  let runID = context.run.identifiers.import_run_id;
  let preview = await readCatalogPreview(client, runID, headers);
  let resolved = await readCatalogIdentityMatches(context, client, preview.rows);
  let desiredBatch = buildReviewBatch(context, preview.rows, resolved);
  const replacingReviewedBatch = (
    context.run.identifiers.decision_set_hash
    && context.run.identifiers.identity_binding_set_hash
    && reviewBatchNeedsReplacement(preview.rows, desiredBatch.accepted)
  );
  if (replacingReviewedBatch) {
    delete context.run.identifiers.decision_set_hash;
    delete context.run.identifiers.identity_binding_set_hash;
    delete context.run.identifiers.apply_ledger_id;
  }
  context.run.identifiers.import_run_version = preview.runVersion;
  context.run.identifiers.preview_hash = preview.previewHash;
  const reviewed = (
    context.run.identifiers.decision_set_hash
    && context.run.identifiers.identity_binding_set_hash
  )
    ? {
        data: {
          run_version: preview.runVersion,
          decision_set_hash: context.run.identifiers.decision_set_hash,
          identity_binding_set_hash: context.run.identifiers.identity_binding_set_hash,
          accepted_count: desiredBatch.accepted.length,
          rejected_count: preview.rows.length - desiredBatch.accepted.length,
        },
      }
    : await client.request("POST", `/v1/catalog-import/runs/${runID}/review-batches`, {
        headers,
        maxBytes: 8 * 1024 * 1024,
        idempotencyKey: catalogMutationKey(context, runID, "review-batch"),
        body: {
          expected_run_version: preview.runVersion,
          expected_preview_hash: preview.previewHash,
          accepted_rows: desiredBatch.accepted,
          reject_unlisted: true,
        },
      });
  context.run.identifiers.import_run_version = reviewed.data.run_version;
  context.run.identifiers.decision_set_hash = reviewed.data.decision_set_hash;
  context.run.identifiers.identity_binding_set_hash = reviewed.data.identity_binding_set_hash;
  const reviewedPreview = await readCatalogPreview(client, runID, headers, { rows: false });
  assertEqual(reviewedPreview.runVersion, reviewed.data.run_version, "reviewed catalog run version");
  const approvalBody = {
    expected_run_version: reviewed.data.run_version,
    expected_preview_hash: reviewedPreview.previewHash,
    approval_evidence_ref: catalogApprovalEvidenceRef(context.run.run_id),
  };
  let approvedRun = await client.request("GET", `/v1/catalog-import/runs/${runID}`, {
    headers,
    idempotent: false,
  });
  let applied;
  let applyLedgerID = context.run.identifiers.apply_ledger_id;
  const resumeAction = catalogPublicationResumeAction(approvedRun.data.state);
  if (resumeAction === "approve") {
    const approved = await withRecentOwnerSessionRetry(
      context.config.authority?.operator_step_up_mode,
      (afterRefresh) => client.request("POST", `/v1/catalog-import/runs/${runID}/approve`, {
        headers,
        idempotencyKey: catalogMutationKey(
          context,
          runID,
          afterRefresh ? "approve-after-refresh" : "approve",
        ),
        body: approvalBody,
      }),
      () => refreshOwnerSession(context, client),
    );
    context.run.identifiers.import_run_version = approved.data.run_version;
    applyLedgerID = approved.data.apply_ledger_id;
    context.run.identifiers.apply_ledger_id = applyLedgerID;
    approvedRun = await client.request("GET", `/v1/catalog-import/runs/${runID}`, {
      headers,
      idempotent: false,
    });
  }
  if (resumeAction === "complete") {
    applied = { data: { run_version: approvedRun.data.version } };
  } else {
    const applyInput = requiredObject(
      approvedRun.data.action_coordinates?.apply,
      "server catalog apply coordinates",
    );
    applyLedgerID = applyInput.apply_ledger_id;
    context.run.identifiers.apply_ledger_id = applyLedgerID;
    assertEqual(applyInput.expected_run_version, approvedRun.data.version, "catalog approved version");
    applied = await client.request("POST", `/v1/catalog-import/runs/${runID}/apply`, {
      headers,
      idempotencyKey: catalogMutationKey(context, runID, "apply"),
      body: {
        ...applyInput,
      },
    });
  }
  const confirmation = await client.poll(
    `/v1/operator/imports/${runID}/published-confirmation`,
    (data) => data.confirmation_state === "confirmed",
    { headers, timeoutMs: context.config.timeouts?.publish_ms ?? 600_000 },
  );
  return {
    identifiers: {
      import_run_version: applied.data.run_version,
      apply_ledger_id: applyLedgerID,
      decision_set_hash: reviewed.data.decision_set_hash,
      identity_binding_set_hash: reviewed.data.identity_binding_set_hash,
    },
    checks: {
      accepted_count: reviewed.data.accepted_count,
      rejected_count: reviewed.data.rejected_count,
      confirmation_state: confirmation.data.confirmation_state,
    },
  };
}

async function reviewAndActivateMappingProfile(context, client, mappingRunID, importKind, headers) {
  const suggestions = [];
  let cursor;
  let runVersion;
  do {
    const query = new URLSearchParams({ limit: "100" });
    if (cursor) query.set("cursor", cursor);
    const page = await client.request(
      "GET",
      `/v1/mapping/runs/${mappingRunID}/suggestions?${query}`,
      { headers, idempotent: false },
    );
    if (runVersion === undefined) {
      runVersion = page.data?.run_version;
    } else if (runVersion !== page.data?.run_version) {
      throw new Error("mapping suggestion authority changed during pagination");
    }
    suggestions.push(...(Array.isArray(page.data?.suggestions) ? page.data.suggestions : []));
    cursor = page.data?.page?.next_cursor;
    if (page.data?.page?.has_more && !cursor) {
      throw new Error("mapping suggestion pagination omitted its next cursor");
    }
    if (suggestions.length > 10_000) {
      throw new Error("mapping suggestions exceed the golden review limit");
    }
  } while (cursor);
  if (suggestions.length === 0) throw new Error("mapping run did not publish reviewable suggestions");

  const acceptedTargets = new Set();
  const decisions = suggestions.map((suggestion) => {
    const decision = mappingSuggestionDecision(suggestion);
    if (decision === "accept") {
      if (acceptedTargets.has(suggestion.target_field)) {
        throw new Error("mapping run published duplicate exact target suggestions");
      }
      acceptedTargets.add(suggestion.target_field);
    }
    return { suggestion, decision };
  });
  const requiredTargets = importKind === "fresh_produce_sheet"
    ? ["display_name", "pack_size", "unit", "selling_price_paise", "stock_quantity"]
    : ["display_name", "selling_price_paise", "stock_quantity"];
  for (const target of requiredTargets) {
    if (!acceptedTargets.has(target)) {
      throw new Error(`mapping run omitted required exact target ${target}`);
    }
  }
  for (const { suggestion, decision } of decisions) {
    if (suggestion.review_state !== "suggested") {
      if (
        suggestion.review_state !== "accepted"
        && suggestion.review_state !== "edited"
        && suggestion.review_state !== "rejected"
      ) {
        throw new Error("mapping suggestion is not reviewable");
      }
      continue;
    }
    await client.request(
      "POST",
      `/v1/mapping/suggestions/${suggestion.suggestion_id}/decision`,
      {
        headers,
        idempotencyKey: goldenMutationKey(
          context,
          suggestion.suggestion_id,
          `mapping-${decision}`,
        ),
        body: {
          decision,
          expected_version: suggestion.version,
        },
      },
    );
  }
  const created = await client.request(
    "POST",
    `/v1/mapping/runs/${mappingRunID}/profiles`,
    {
      headers,
      idempotencyKey: goldenMutationKey(context, mappingRunID, "mapping-profile-create"),
      body: { mapping_run_id: mappingRunID },
    },
  );
  const candidate = requiredObject(created.data?.profile, "mapping profile candidate");
  const activated = await withRecentOwnerSessionRetry(
    context.config.authority?.operator_step_up_mode,
    async (afterRefresh) => client.request(
      "POST",
      `/v1/mapping/profiles/${candidate.mapping_profile_id}/activate`,
      {
        headers: await optionalStepUpHeader(context, headers),
        idempotencyKey: goldenMutationKey(
          context,
          candidate.mapping_profile_id,
          afterRefresh
            ? "mapping-profile-activate-after-refresh"
            : "mapping-profile-activate",
        ),
        body: { expected_version: candidate.state_version },
      },
    ),
    () => refreshOwnerSession(context, client),
  );
  const profile = requiredObject(activated.data?.profile, "active mapping profile");
  if (
    profile.state !== "active"
    || profile.created_from_run_id !== mappingRunID
    || profile.import_kind !== importKind
    || !Number.isSafeInteger(profile.profile_version)
    || profile.profile_version < 1
  ) {
    throw new Error("mapping profile activation did not preserve its server authority");
  }
  return profile;
}

export function mappingSuggestionDecision(suggestion) {
  return (
    suggestion?.suggestion_type === "column_mapping"
    && suggestion?.reason_code === "header_dictionary_exact_v1"
    && suggestion?.provider_key === "none"
    && suggestion?.confidence === 100
    && /^column:[1-9]\d*$/.test(suggestion?.source_ref ?? "")
    && typeof suggestion?.target_field === "string"
    && suggestion.target_field.length > 0
  )
    ? "accept"
    : "reject";
}

export async function readTrustedCatalogValidationRows(client, parseRunID, headers, mappingProfile) {
  const rows = [];
  let cursor;
  let importKind;
  do {
    const query = new URLSearchParams({ limit: "99" });
    if (cursor) query.set("cursor", cursor);
    const page = await client.request(
      "GET",
      `/v1/imports/parse-runs/${parseRunID}/rows?${query}`,
      { headers, idempotent: false },
    );
    if (importKind === undefined) {
      importKind = page.data?.import_kind;
    } else if (importKind !== page.data?.import_kind) {
      throw new Error("parse-row authority changed during pagination");
    }
    const pageRows = Array.isArray(page.data?.rows) ? page.data.rows : [];
    for (const row of pageRows) {
      if (row?.row_state !== "staged" && row?.row_state !== "parser_error") continue;
      rows.push(trustedCatalogValidationRow(row, mappingProfile));
      if (rows.length > 10_000) {
        throw new Error("catalog validation rows exceed the 10,000-row batch limit");
      }
    }
    cursor = page.data?.page?.next_cursor;
    if (page.data?.page?.has_more && !cursor) {
      throw new Error("parse-row pagination omitted its next cursor");
    }
  } while (cursor);
  if (importKind !== "stock_sheet" && importKind !== "fresh_produce_sheet") {
    throw new Error("parse rows omitted a supported import kind");
  }
  if (mappingProfile?.importKind !== importKind) {
    throw new Error("mapping profile import kind does not match the parse rows");
  }
  if (rows.length === 0) {
    throw new Error("parse rows did not contain catalog validation input");
  }
  return rows;
}

function trustedCatalogValidationRow(row, mappingProfile) {
  if (
    !/^[0-9a-f]{8}-[0-9a-f]{4}-[1-8][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/i.test(
      row?.staged_row_id ?? "",
    )
    || !Number.isSafeInteger(row?.source_row_number)
    || row.source_row_number < 1
    || typeof row?.source_sheet_name !== "string"
    || row.source_sheet_name.length === 0
    || !/^sha256:[a-f0-9]{64}$/.test(row?.row_hash ?? "")
    || row?.normalized_values === null
    || typeof row?.normalized_values !== "object"
    || Array.isArray(row.normalized_values)
    || !Array.isArray(row?.parser_errors)
  ) {
    throw new Error("parse row omitted its safe catalog authority");
  }
  const fieldMap = requiredObject(mappingProfile?.fieldMap, "mapping profile field map");
  const fields = {};
  for (const [target, sourceReference] of Object.entries(fieldMap)) {
    if (!/^column:[1-9]\d*$/.test(sourceReference)) {
      throw new Error("mapping profile contains a non-canonical source reference");
    }
    const field = catalogCandidateField(target);
    const value = row.normalized_values[target];
    if (value !== undefined && value !== null && typeof value !== "string") {
      throw new Error("parse row contains a non-string normalized catalog field");
    }
    if (
      field === "stock_quantity"
      && mappingProfile.importKind === "stock_sheet"
      && typeof value === "string"
      && !value.endsWith(".000")
      && parserErrorAllowsOmittedMappedValue(row, field, sourceReference)
    ) {
      continue;
    }
    if (typeof value === "string") fields[field] = value;
  }
  fields.catalog_kind = mappingProfile.importKind === "fresh_produce_sheet"
    ? "fresh_produce"
    : "packaged";
  if (fields.image_upload_id) {
    throw new Error("parse row image readiness must be resolved by the catalog service");
  }
  return {
    coordinate: {
      staged_row_id: row.staged_row_id,
      source_sheet_name: row.source_sheet_name,
      source_row_number: row.source_row_number,
      row_sha256: row.row_hash,
    },
    candidate: { fields },
    issues: row.parser_errors.length === 0
      ? []
      : ["catalog_import.missing_required_field"],
    duplicate_candidates: [],
    decision: "hold",
    decision_version: 1,
  };
}

function parserErrorAllowsOmittedMappedValue(row, field, sourceReference) {
  if (row?.row_state !== "parser_error") return false;
  const column = Number.parseInt(String(sourceReference).slice("column:".length), 10);
  if (!Number.isSafeInteger(column) || column < 1) return false;
  const expectedFieldPath = `raw_values[${column - 1}]`;
  const allowedCodes = field === "stock_quantity"
    ? new Set([
        "import_parser.invalid_quantity",
        "import_parser.whole_pack_quantity_required",
      ])
    : new Set();
  return row.parser_errors.some(
    (error) => allowedCodes.has(error?.code) && error?.field_path === expectedFieldPath,
  );
}

function catalogCandidateField(target) {
  const fields = {
    item_code: "item_code",
    barcode: "barcode",
    display_name: "product_name",
    brand: "brand",
    category: "category_hint",
    pack_size: "pack_size",
    unit: "unit_of_measure",
    mrp_paise: "mrp_paise",
    selling_price_paise: "selling_price_paise",
    stock_quantity: "stock_quantity",
    tax_hints: "tax_hint",
    active_marker: "active",
    image_reference: "image_upload_id",
  };
  const field = fields[target];
  if (!field) throw new Error("mapping profile contains an unsupported target field");
  return field;
}

export function catalogPublicationResumeAction(state) {
  switch (String(state ?? "").trim()) {
    case "approved":
    case "applying":
      return "apply";
    case "applied":
      return "complete";
    default:
      return "approve";
  }
}

async function readCatalogIdentityMatches(context, client, rows) {
  const listings = [];
  let after = "";
  do {
    const query = new URLSearchParams({ limit: "200" });
    if (after) query.set("after_listing_id", after);
    const page = await client.request("GET", `/v1/operator/catalog/listings?${query}`, {
      idempotent: false,
    });
    const pageListings = Array.isArray(page.data?.listings) ? page.data.listings : [];
    listings.push(...pageListings);
    after = page.data?.has_more ? String(page.data?.next_cursor ?? "") : "";
    if (page.data?.has_more && !after) {
      throw new Error("operator catalog pagination omitted its next cursor");
    }
    if (listings.length > 10_000) throw new Error("operator catalog exceeds the golden identity limit");
  } while (after);
  const bySKU = new Map();
  for (const listing of listings) {
    const sku = canonicalItemCode(listing.local_sku);
    if (!sku) continue;
    const existing = bySKU.get(sku) ?? [];
    existing.push(listing);
    bySKU.set(sku, existing);
  }
  const matches = {};
  const facts = {};
  for (const row of rows) {
    const stagedRowID = row.coordinate?.staged_row_id;
    const sku = canonicalItemCode(row.candidate?.fields?.item_code);
    if (!stagedRowID || !sku) continue;
    const exact = bySKU.get(sku) ?? [];
    if (exact.length > 1) {
      matches[stagedRowID] = { ambiguous: true };
      continue;
    }
    if (exact.length !== 1) continue;
    const listing = exact[0];
    matches[stagedRowID] = existingIdentitySelection(stagedRowID, listing);
    facts[stagedRowID] = {
      product_name: listing.display_name,
      category_hint: listing.category_name,
      pack_size: listing.pack_size,
      unit_of_measure: listing.unit_of_measure,
    };
  }
  return { matches, facts };
}

function existingIdentitySelection(stagedRowID, listing) {
  const requiredUUID = (value, field) => {
    const normalized = String(value ?? "").trim();
    if (!/^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/i.test(normalized)) {
      throw new Error(`operator catalog ${field} is not a canonical identity`);
    }
    return normalized;
  };
  const requiredVersion = (value, field) => {
    const normalized = Number(value);
    if (!Number.isSafeInteger(normalized) || normalized < 1) {
      throw new Error(`operator catalog ${field} is not a positive version`);
    }
    return normalized;
  };
  return {
    binding_row_id: stagedRowID,
    category: {
      disposition: "existing",
      selected_id: requiredUUID(listing.category_id, "category_id"),
      expected_version: 0,
      rename_intent: "preserve",
      approved_name: "",
    },
    product: {
      disposition: "existing",
      selected_id: requiredUUID(listing.product_id, "product_id"),
      expected_version: 0,
      rename_intent: "preserve",
      approved_name: "",
    },
    listing: {
      disposition: "existing",
      selected_id: requiredUUID(listing.listing_id, "listing_id"),
      expected_version: requiredVersion(listing.version, "listing version"),
      rename_intent: "not_applicable",
      approved_name: "",
    },
    stock: {
      disposition: "existing",
      selected_id: requiredUUID(listing.stock_snapshot_id, "stock_snapshot_id"),
      expected_version: requiredVersion(listing.stock_version, "stock version"),
      rename_intent: "not_applicable",
      approved_name: "",
    },
  };
}

function reviewBatchNeedsReplacement(previewRows, acceptedRows) {
  const previewByID = new Map(previewRows.map((row) => [row.coordinate?.staged_row_id, row]));
  return acceptedRows.some((accepted) => {
    const row = previewByID.get(accepted.staged_row_id);
    if (!row) return true;
    const currentFields = row.candidate?.fields ?? {};
    const desiredFields = accepted.approved_candidate?.fields ?? {};
    return Object.entries(desiredFields).some(([field, value]) =>
      String(currentFields[field] ?? "") !== String(value ?? ""));
  });
}

async function refreshOwnerSession(context, client) {
  const priorProof = await context.secrets.read("owner.device-proof");
  await context.secrets.write(
    "owner.device-proof",
    `v1:${randomUUID()}:${randomBytes(32).toString("base64url")}`,
  );
  let refreshed;
  try {
    const ownerPhone = await context.secrets.readPath(
      required(context.config.secret_files?.owner_phone_e164, "owner phone file"),
    );
    refreshed = await login(context, client, "owner", "operator_web", ownerPhone, false);
  } catch (error) {
    await context.secrets.write("owner.device-proof", priorProof);
    throw error;
  }
  assertEqual(refreshed.actor_id, context.run.identifiers.owner_actor_id, "refreshed owner actor");
  assertEqual(refreshed.tenant_id, context.run.identifiers.tenant_id, "refreshed owner tenant");
  context.run.identifiers.owner_device_binding_id = refreshed.device_binding_id;
  await persistBootstrapSession(context, "owner");
}

async function persistBootstrapSession(context, actor) {
  const files = context.config.bootstrap?.session_files?.[actor];
  if (!files) return;
  for (const [kind, secretName] of Object.entries({
    cookie: `${actor}.cookie`,
    device_proof: `${actor}.device-proof`,
    bearer: `${actor}.bearer`,
  })) {
    if (!files[kind] || !await context.secrets.has(secretName)) continue;
    await context.secrets.writePath(files[kind], await context.secrets.read(secretName));
  }
}

export function recentSessionRefreshRequired(error) {
  return new Set([
    "auth.step_up_required",
    "auth.session_expired",
    "auth.session_missing",
    "auth.device_binding_failed",
  ]).has(error?.code);
}

export async function withRecentOwnerSessionRetry(
  authorityMode,
  execute,
  refresh,
) {
  try {
    return await execute(false);
  } catch (error) {
    if (
      authorityMode !== "recent_session"
      || !recentSessionRefreshRequired(error)
    ) {
      throw error;
    }
    await refresh();
    return execute(true);
  }
}

export function catalogApprovalEvidenceRef(runID) {
  const value = `approval:golden-${String(runID).trim()}`;
  if (!/^approval:[A-Za-z0-9][A-Za-z0-9_-]{0,127}$/.test(value)) {
    throw new Error("golden run ID cannot form a catalog approval evidence reference");
  }
  return value;
}

async function publishImages(context, clientFor) {
  const owner = clientFor("owner");
  const headers = scopeHeaders(context.run);
  const page = await owner.request("GET", "/v1/operator/catalog/listings?limit=200", { headers, idempotent: false });
  const listings = page.data.listings ?? [];
  const selected = listings.slice(0, context.config.inputs?.publish_listing_count ?? 3);
  if (selected.length === 0) throw new Error("no operator catalog listings were published");
  const imageFile = context.config.secret_files?.product_image;
  const imageUploadIDs = Array.isArray(context.run.identifiers.product_image_upload_ids)
    ? [...context.run.identifiers.product_image_upload_ids]
    : [];
  const completed = [];
  for (const [index, listing] of selected.entries()) {
    let current = listing;
    if (imageFile && listing.primary_image_state !== "ready") {
      const upload = await uploadProductImage(
        context,
        owner,
        headers,
        imageFile,
        imageUploadIDs[index],
        async (uploadID) => {
          imageUploadIDs[index] = uploadID;
          context.run.identifiers.product_image_upload_ids = imageUploadIDs;
          await context.checkpoint?.();
        },
      );
      current = (await owner.request("POST", `/v1/operator/catalog/listings/${listing.listing_id}/primary-image`, {
        headers,
        body: {
          store_id: context.run.identifiers.store_id,
          outlet_id: context.run.identifiers.outlet_id,
          listing_id: listing.listing_id,
          image_upload_id: upload,
          expected_listing_version: listing.version,
        },
      })).data.listing;
    }
    if (listingNeedsUnhide(current)) {
      current = (await owner.request("POST", `/v1/operator/catalog/listings/${listing.listing_id}/visibility`, {
        headers,
        body: {
          store_id: context.run.identifiers.store_id,
          outlet_id: context.run.identifiers.outlet_id,
          listing_id: listing.listing_id,
          action: "unhide",
          reason_code: "operator_review",
          expected_listing_version: current.version,
        },
      })).data.listing;
    }
    completed.push(current);
  }
  const readbackPage = await owner.request("GET", "/v1/operator/catalog/listings?limit=200", {
    headers,
    idempotent: false,
  });
  const selectedIDs = new Set(selected.map((item) => item.listing_id));
  const visible = (readbackPage.data.listings ?? []).filter(
    (item) => selectedIDs.has(item.listing_id)
      && item.status === "published"
      && item.is_orderable === true
      && (!imageFile || item.primary_image_state === "ready"),
  );
  if (visible.length !== selected.length) {
    throw new Error("operator catalog readback did not expose the published image sample");
  }
  return {
    identifiers: { primary_listing_id: selected[0].listing_id, published_listing_count: selected.length },
    checks: {
      published_visible_count: visible.length,
      customer_readback_deferred: true,
      images_ready: completed.every(
        (item) => !imageFile || (item.primary_image_state === "ready" && item.is_orderable === true),
      ),
    },
  };
}

export function listingNeedsUnhide(listing) {
  return listing?.status !== "published" || listing?.is_orderable !== true;
}

async function customerSession(context, clientFor) {
  const customer = clientFor("customer");
  let android;
  let session;
  if (context.config.device_mode === "android") {
    android = await androidFor(context, "customer-session");
    const proof = await context.secrets.read("customer.device-proof");
    session = (await customer.request("POST", "/v1/auth/session/context", {
      body: { client_surface: "customer_app", device_binding_proof: proof },
    })).data;
  } else {
    const phone = await context.secrets.readPath(required(
      context.config.secret_files?.customer_phone_e164,
      "customer phone file",
    ));
    session = await login(context, customer, "customer", "customer_app", phone, true);
  }
  return {
    identifiers: { customer_actor_id: session.actor_id, customer_device_binding_id: session.device_binding_id },
    checks: {
      actor_type: session.actor_type,
      assurance_level: session.assurance_level,
      ...androidChecks(android),
    },
  };
}

async function customerAddress(context, client) {
  const headers = scopeHeaders(context.run);
  const address = requiredObject(context.config.inputs?.customer_address, "config.inputs.customer_address");
  let android;
  if (context.config.device_mode === "android") {
    android = await androidFor(context, "customer-address", {
      address_route: customerAddressFormRoute(address),
    });
  } else {
    await client.request("POST", "/v1/customer/addresses/confirm", { headers, body: address });
  }
  const confirmed = await client.request("GET", "/v1/customer/addresses/selected", {
    headers,
    idempotent: false,
  });
  if (!confirmed.data.serviceable) throw new Error("customer address is not serviceable");
  assertEqual(confirmed.data.store_id, context.run.identifiers.store_id, "address store");
  assertEqual(confirmed.data.outlet_id, context.run.identifiers.outlet_id, "address outlet");
  return {
    identifiers: {
      address_id: confirmed.data.address_id,
      address_version: confirmed.data.address_version,
      serviceability_decision_id: confirmed.data.decision_id,
    },
    checks: {
      serviceable: confirmed.data.serviceable,
      distance_meters: confirmed.data.distance_meters,
      ...androidChecks(android),
    },
  };
}

async function customerBrowseCart(context, client, ownerClient) {
  const headers = scopeHeaders(context.run);
  const catalog = await client.request("GET", "/v1/catalog/listings?limit=50", { headers, idempotent: false });
  const commercial = await ownerClient.request(
    "GET",
    "/v1/operator/commercial-configuration",
    { headers, idempotent: false },
  );
  const cartPlan = minimumWholePackCartPlan({
    listings: catalog.data.listings ?? [],
    preferredListingID: context.run.identifiers.primary_listing_id,
    minimumOrderSubtotalPaise: commercial.data.minimum_order_subtotal_paise,
  });
  const primaryLine = cartPlan[0];
  const listing = (catalog.data.listings ?? []).find(
    (entry) => entry.listing_id === primaryLine.listing_id,
  );
  if (!listing) throw new Error("customer catalog is empty");
  context.run.identifiers.primary_listing_id = primaryLine.listing_id;
  if (context.config.device_mode === "android" && context.config.mode === "demo") {
    await ensureDemoImmediateWindow(context, ownerClient, headers);
  }
  const android = context.config.device_mode === "android"
    ? await androidFor(context, "customer-browse-cart", {
      steps: customerCartAndroidSteps(cartPlan),
    })
    : undefined;
  const current = await client.request("GET", "/v1/customer/cart", { headers, idempotent: false });
  const cart = context.config.device_mode === "android"
    ? current
    : await client.request("PUT", "/v1/customer/cart", {
      headers,
      body: customerCartReplacePlanBody(current.data.version, cartPlan),
    });
  const lines = cart.data.lines ?? [];
  if (
    cartPlan.some((planned) => !lines.some(
      (line) => line.listing_id === planned.listing_id && line.quantity === planned.quantity,
    ))
  ) {
    throw new Error("customer cart readback did not contain the Android-selected quantities");
  }
  const { quote, window } = await createCheckoutQuote(context, client, headers);
  return {
    identifiers: {
      cart_id: cart.data.cart_id,
      cart_version: cart.data.version,
      quote_id: quote.data.quote_id,
      window_slot_id: window.slot_id,
      window_slot_version: window.version,
      stock_quantity_before_order: listing.stock?.quantity_available,
      stock_decrement_quantity: `${primaryLine.quantity}.000`,
    },
    checks: {
      cart_state: cart.data.state,
      subtotal_paise: cart.data.subtotal_paise,
      cart_quantity: cartPlan.reduce((total, line) => total + line.quantity, 0),
      cart_listing_count: cartPlan.length,
      minimum_order_subtotal_paise:
        commercial.data.minimum_order_subtotal_paise,
      payment_method: "cod",
      ...androidChecks(android),
    },
  };
}

export function customerCartReplaceBody(expectedVersion, listingID, quantity = 1) {
  return {
    expected_version: expectedVersion,
    lines: [{ listing_id: listingID, quantity }],
  };
}

export function customerCartReplacePlanBody(expectedVersion, plan) {
  return {
    expected_version: expectedVersion,
    lines: plan.map(({ listing_id, quantity }) => ({ listing_id, quantity })),
  };
}

export function minimumWholePackCartPlan({
  listings,
  preferredListingID,
  minimumOrderSubtotalPaise,
}) {
  if (
    !Array.isArray(listings)
    || !Number.isSafeInteger(minimumOrderSubtotalPaise)
    || minimumOrderSubtotalPaise <= 0
  ) {
    throw new Error("catalog pricing cannot form a whole-pack pilot cart");
  }
  const ordered = [
    ...listings.filter((listing) => listing?.listing_id === preferredListingID),
    ...listings.filter((listing) => listing?.listing_id !== preferredListingID),
  ];
  const plan = [];
  let subtotal = 0;
  for (const listing of ordered) {
    const listingID = listing?.listing_id;
    const sellingPricePaise = listing?.price?.selling_price_paise;
    const quantityAvailable = listing?.stock?.quantity_available;
    if (
      typeof listingID !== "string"
      || listingID.length === 0
      || !Number.isSafeInteger(sellingPricePaise)
      || sellingPricePaise <= 0
      || typeof quantityAvailable !== "string"
      || !/^(?:0|[1-9]\d*)\.000$/.test(quantityAvailable)
      || listing?.is_orderable !== true
    ) {
      continue;
    }
    const available = Math.min(Number(quantityAvailable.slice(0, -4)), 99);
    if (!Number.isSafeInteger(available) || available <= 0) continue;
    const needed = Math.ceil((minimumOrderSubtotalPaise - subtotal) / sellingPricePaise);
    const quantity = Math.min(available, Math.max(1, needed));
    plan.push({
      listing_id: listingID,
      quantity,
      selling_price_paise: sellingPricePaise,
      quantity_available: quantityAvailable,
    });
    subtotal += quantity * sellingPricePaise;
    if (subtotal >= minimumOrderSubtotalPaise) return plan;
  }
  throw new Error("published pilot stock cannot satisfy the minimum order");
}

export function customerCartAndroidSteps(plan) {
  const steps = [];
  for (const line of plan) {
    steps.push({
      action: "wait",
      selector: `id='golden-add-product-${line.listing_id}'`,
      timeout_ms: 60_000,
    });
    steps.push({
      action: "press",
      selector: `id='golden-add-product-${line.listing_id}'`,
    });
    for (let quantity = 1; quantity < line.quantity; quantity += 1) {
      steps.push({
        action: "press",
        selector: `id='golden-increase-product-${line.listing_id}'`,
      });
    }
  }
  return [
    ...steps,
    {
      action: "wait",
      selector: "id='golden-open-cart'",
      timeout_ms: 60_000,
    },
    { action: "press", selector: "id='golden-open-cart'" },
    {
      action: "wait",
      selector: "id='instamart-cart-webview'",
      timeout_ms: 60_000,
    },
    { action: "press", selector: "label='Proceed to pay'" },
    {
      action: "wait",
      selector: "id='golden-delivery-window-first'",
      timeout_ms: 60_000,
    },
    { action: "press", selector: "id='golden-delivery-window-first'" },
    { action: "press", selector: "label='Proceed to pay'" },
    {
      action: "wait",
      selector: "id='instamart-payment-webview'",
      timeout_ms: 60_000,
    },
  ];
}

export function customerCODAndroidSteps() {
  return [
    {
      action: "wait",
      selector: "id='golden-open-cart'",
      timeout_ms: 60_000,
    },
    { action: "press", selector: "id='golden-open-cart'" },
    {
      action: "wait",
      selector: "id='instamart-cart-webview'",
      timeout_ms: 60_000,
    },
    { action: "press", selector: "label='Proceed to pay'" },
    {
      action: "wait",
      selector: "id='golden-delivery-window-first'",
      timeout_ms: 60_000,
    },
    { action: "press", selector: "id='golden-delivery-window-first'" },
    { action: "press", selector: "label='Proceed to pay'" },
    {
      action: "wait",
      selector: "id='instamart-payment-webview'",
      timeout_ms: 60_000,
    },
    {
      action: "press",
      selector: "label='Cash on delivery. Pay when your order arrives. Place order'",
    },
    {
      action: "wait",
      text: "Your order",
      timeout_ms: 60_000,
    },
  ];
}

export function minimumWholePackCartQuantity({
  sellingPricePaise,
  minimumOrderSubtotalPaise,
  quantityAvailable,
}) {
  if (
    !Number.isSafeInteger(sellingPricePaise)
    || sellingPricePaise <= 0
    || !Number.isSafeInteger(minimumOrderSubtotalPaise)
    || minimumOrderSubtotalPaise <= 0
    || typeof quantityAvailable !== "string"
    || !/^(?:0|[1-9]\d*)\.000$/.test(quantityAvailable)
  ) {
    throw new Error("catalog pricing cannot form a whole-pack pilot cart");
  }
  const available = Number(quantityAvailable.slice(0, -4));
  const required = Math.max(
    1,
    Math.ceil(minimumOrderSubtotalPaise / sellingPricePaise),
  );
  if (!Number.isSafeInteger(available) || required > available || required > 99) {
    throw new Error("published pilot stock cannot satisfy the minimum order");
  }
  return required;
}

async function admitCODOrder(context, client) {
  let order;
  let android;
  let quoteID = context.run.identifiers.quote_id;
  if (context.config.device_mode === "android") {
    android = await androidFor(context, "cod-order-admission", {
      steps: customerCODAndroidSteps(),
    });
    const readback = await client.request("GET", "/v1/customer/orders", {
      headers: scopeHeaders(context.run),
      idempotent: false,
    });
    order = (readback.data.orders ?? readback.data ?? [])[0];
    if (!order?.order_id) throw new Error("COD Android flow did not create an order");
  } else {
    const headers = scopeHeaders(context.run);
    try {
      order = (await client.request("POST", "/v1/customer/orders", {
        headers,
        body: { quote_id: quoteID },
      })).data;
    } catch (error) {
      if (!checkoutQuoteRefreshRequired(error)) throw error;
      const refreshed = await createCheckoutQuote(context, client, headers);
      quoteID = refreshed.quote.data.quote_id;
      order = (await client.request("POST", "/v1/customer/orders", {
        headers,
        body: { quote_id: quoteID },
      })).data;
    }
  }
  return {
    identifiers: { order_id: order.order_id, quote_id: quoteID },
    checks: { status: order.status, cod_due_paise: order.cod_due_paise, ...androidChecks(android) },
  };
}

async function createCheckoutQuote(context, client, headers) {
  const windows = await client.request(
    "GET",
    `/v1/customer/fulfilment-windows?address_id=${encodeURIComponent(context.run.identifiers.address_id)}&address_version=${context.run.identifiers.address_version}`,
    { headers, idempotent: false },
  );
  const window = windows.data.windows?.[0];
  if (!window) throw new Error("no customer fulfilment window is available");
  const quote = await client.request("POST", "/v1/customer/checkout/preview", {
    headers,
    body: {
      address_id: context.run.identifiers.address_id,
      address_version: context.run.identifiers.address_version,
      window_slot_id: window.slot_id,
      window_slot_version: window.version,
      payment_method: "cod",
    },
  });
  return { quote, window };
}

export function checkoutQuoteRefreshRequired(error) {
  return error?.code === "order.quote_stale"
    || error?.code === "order.window_unavailable";
}

async function observeOrder(context, client) {
  const orders = await client.request("GET", "/v1/operator/orders", {
    headers: scopeHeaders(context.run),
    idempotent: false,
  });
  const order = findOrder(orders.data, context.run.identifiers.order_id);
  const firstOrderLineID = order.lines?.[0]?.order_line_id;
  if (!firstOrderLineID) throw new Error("operator order readback omitted order lines");
  return {
    identifiers: { first_order_line_id: firstOrderLineID },
    checks: { status: order.status, order_visible: true },
  };
}

async function pickerFulfilment(context, client, customerClient, ownerClient) {
  const headers = scopeHeaders(context.run);
  if (context.config.device_mode === "android") {
    const before = await client.request("GET", "/v1/picker/tasks", {
      headers,
      idempotent: false,
    });
    const task = findOrder(before.data, context.run.identifiers.order_id);
    const android = await androidFor(context, "picker-fulfilment", {
      steps: pickerFulfilmentAndroidSteps(
        context.config.android.stages["picker-fulfilment"].steps,
        task,
      ),
    });
    const readback = await client.request("GET", "/v1/picker/tasks", {
      headers,
      idempotent: false,
    });
    const completed = findOrder(readback.data, context.run.identifiers.order_id);
    if (!["packed", "complete", "completed"].includes(completed.picker_task_state)) {
      throw new Error("picker Android flow did not reach packed");
    }
    return {
      checks: {
        status: completed.status,
        task_state: completed.picker_task_state,
        ...androidChecks(android),
      },
    };
  }
  const taskRead = await readStaffTasksWithSession(
    context,
    client,
    "picker",
    "picker_app",
    "picker_phone_e164",
    "/v1/picker/tasks",
    headers,
  );
  const tasks = taskRead.response;
  let task = findOrder(tasks.data, context.run.identifiers.order_id);
  let result;
  try {
    result = await orderAction(client, "picker", task.order_id, "picker_claim", headers);
  } catch (error) {
    if (!pickerDeferredWindowRecoveryRequired(context, task, error)) throw error;
    task = await replaceDeferredDemoOrder(
      context,
      customerClient,
      ownerClient,
      headers,
      task,
    );
    result = await orderAction(client, "picker", task.order_id, "picker_claim", headers);
  }
  for (const line of task.lines ?? []) {
    result = await orderAction(client, "picker", task.order_id, "line_picked", headers, { order_line_id: line.order_line_id });
  }
  result = await orderAction(client, "picker", task.order_id, "pack", headers);
  return {
    identifiers: { picker_actor_id: taskRead.actorID },
    checks: { status: result.status, task_state: result.task_state },
  };
}

export function pickerFulfilmentAndroidSteps(configuredSteps, task) {
  const orderID = required(task?.order_id, "picker task order");
  const steps = [
    ...resumableStaffLoginSteps(configuredSteps, "picker"),
    {
      action: "wait",
      selector: `id='golden-picker-task-${orderID}'`,
      timeout_ms: 60_000,
    },
  ];
  if (task.picker_task_state === "available") {
    steps.push(
      {
        action: "wait",
        selector: `id='golden-picker-claim-${orderID}'`,
        timeout_ms: 60_000,
      },
      {
        action: "press",
        selector: `id='golden-picker-claim-${orderID}'`,
      },
    );
  }
  for (const line of task.lines ?? []) {
    if (line.state !== "reserved") continue;
    steps.push(
      {
        action: "wait",
        selector: `id='golden-picker-line-picked-${line.order_line_id}'`,
        timeout_ms: 60_000,
      },
      {
        action: "press",
        selector: `id='golden-picker-line-picked-${line.order_line_id}'`,
      },
    );
  }
  if (!["packed", "complete", "completed"].includes(task.picker_task_state)) {
    steps.push(
      {
        action: "wait",
        selector: `id='golden-picker-pack-${orderID}'`,
        timeout_ms: 60_000,
      },
      {
        action: "press",
        selector: `id='golden-picker-pack-${orderID}'`,
      },
    );
  }
  return steps;
}

export function riderDeliveryAndroidSteps(configuredSteps, task) {
  const orderID = required(task?.order_id, "rider task order");
  const steps = [
    ...resumableStaffLoginSteps(configuredSteps, "rider"),
    {
      action: "wait",
      selector: `id='golden-rider-task-${orderID}'`,
      timeout_ms: 60_000,
    },
  ];
  const state = task.delivery_task_state;
  const actions = [];
  if (state === "available") {
    actions.push("claim", "pickup", "start", "cod", "delivered");
  } else if (state === "claimed") {
    actions.push("pickup", "start", "cod", "delivered");
  } else if (state === "picked_up") {
    actions.push("start", "cod", "delivered");
  } else if (state === "out_for_delivery") {
    if (task.cod_collected_paise !== task.cod_due_paise) actions.push("cod");
    actions.push("delivered");
  }
  for (const action of actions) {
    const selector = `id='golden-rider-${action}-${orderID}'`;
    steps.push(
      { action: "wait", selector, timeout_ms: 60_000 },
      { action: "press", selector },
    );
  }
  return steps;
}

function resumableStaffLoginSteps(configuredSteps, actor) {
  if (!Array.isArray(configuredSteps)) {
    throw new Error(`${actor} Android steps are missing`);
  }
  const phoneSelector = `id='golden-${actor}-phone-input'`;
  const sendSelector = `id='golden-${actor}-send-code'`;
  const otpSelector = `id='golden-${actor}-otp-input'`;
  const verifySelector = `id='golden-${actor}-verify'`;
  const workspaceSelector = `id='golden-${actor}-workspace'`;
  const find = (action, selector) => {
    const step = configuredSteps.find(
      (candidate) =>
        candidate?.action === action && candidate?.selector === selector,
    );
    if (!step) throw new Error(`${actor} Android ${action} step is missing`);
    return step;
  };
  return [
    {
      action: "wait_any",
      selectors: [phoneSelector, workspaceSelector],
      timeout_ms: 60_000,
    },
    {
      ...find("fill", phoneSelector),
      action: "fill_if_present",
      timeout_ms: 1_000,
    },
    {
      ...find("press", sendSelector),
      action: "press_if_present",
      timeout_ms: 1_000,
    },
    {
      ...find("fill", otpSelector),
      action: "fill_if_present",
      timeout_ms: 30_000,
    },
    {
      ...find("press", verifySelector),
      action: "press_if_present",
      timeout_ms: 1_000,
    },
    {
      action: "wait",
      selector: workspaceSelector,
      timeout_ms: 60_000,
    },
  ];
}

export function pickerDeferredWindowRecoveryRequired(context, task, error, now = new Date()) {
  if (
    context?.config?.mode !== "demo"
    || error?.code !== "order.lifecycle_invalid_transition"
    || !["confirmed", "scheduled"].includes(task?.status)
    || task?.picker_task_state !== "available"
  ) {
    return false;
  }
  const startsAt = Date.parse(task?.window_snapshot?.starts_at ?? "");
  return Number.isFinite(startsAt) && startsAt - 60 * 60_000 > now.getTime();
}

async function replaceDeferredDemoOrder(
  context,
  customerClient,
  ownerClient,
  headers,
  deferredTask,
) {
  const sourceOrderID = required(deferredTask.order_id, "deferred picker order");
  const priorRecovery = context.run.identifiers.deferred_picker_recovery_source_order_id;
  if (priorRecovery && priorRecovery !== sourceOrderID) {
    throw new Error("demo picker recovery is limited to one deferred order");
  }
  context.run.identifiers.deferred_picker_recovery_source_order_id = sourceOrderID;
  const windowPlan = await ensureDemoImmediateWindow(context, ownerClient, headers);
  const catalog = await customerClient.request(
    "GET",
    `/v1/catalog/listings/${context.run.identifiers.primary_listing_id}`,
    { headers, idempotent: false },
  );
  const listing = requiredObject(catalog.data.listing, "golden catalog listing");
  const commercial = await ownerClient.request(
    "GET",
    "/v1/operator/commercial-configuration",
    { headers, idempotent: false },
  );
  const cartQuantity = minimumWholePackCartQuantity({
    sellingPricePaise: listing.price?.selling_price_paise,
    minimumOrderSubtotalPaise: commercial.data.minimum_order_subtotal_paise,
    quantityAvailable: listing.stock?.quantity_available,
  });
  const currentCart = await customerClient.request(
    "GET",
    "/v1/customer/cart",
    { headers, idempotent: false },
  );
  const currentLines = currentCart.data.lines ?? [];
  const desiredCart = (
    currentCart.data.state === "active"
    && currentLines.length === 1
    && currentLines[0].listing_id === listing.listing_id
    && currentLines[0].quantity === cartQuantity
  )
    ? currentCart
    : await customerClient.request("PUT", "/v1/customer/cart", {
      headers,
      idempotencyKey: goldenMutationKey(context, sourceOrderID, "deferred-cart"),
      body: customerCartReplaceBody(
        currentCart.data.version ?? 0,
        listing.listing_id,
        cartQuantity,
      ),
    });
  const windows = await customerClient.request(
    "GET",
    `/v1/customer/fulfilment-windows?address_id=${encodeURIComponent(context.run.identifiers.address_id)}&address_version=${context.run.identifiers.address_version}`,
    { headers, idempotent: false },
  );
  const window = selectImmediatePickingWindow(
    windows.data.windows ?? [],
    new Date(),
    windowPlan,
  );
  if (!window) throw new Error("demo fulfilment window was not immediately pickable");
  const quote = await customerClient.request("POST", "/v1/customer/checkout/preview", {
    headers,
    idempotencyKey: goldenMutationKey(context, sourceOrderID, "deferred-quote"),
    body: {
      address_id: context.run.identifiers.address_id,
      address_version: context.run.identifiers.address_version,
      window_slot_id: window.slot_id,
      window_slot_version: window.version,
      payment_method: "cod",
    },
  });
  const order = await customerClient.request("POST", "/v1/customer/orders", {
    headers,
    idempotencyKey: goldenMutationKey(context, sourceOrderID, "deferred-order"),
    body: { quote_id: quote.data.quote_id },
  });
  const observed = await ownerClient.request("GET", "/v1/operator/orders", {
    headers,
    idempotent: false,
  });
  const operatorOrder = findOrder(observed.data, order.data.order_id);
  const firstOrderLineID = operatorOrder.lines?.[0]?.order_line_id;
  if (!firstOrderLineID) throw new Error("replacement order omitted its first line");
  Object.assign(context.run.identifiers, {
    cart_id: desiredCart.data.cart_id,
    cart_version: desiredCart.data.version,
    quote_id: quote.data.quote_id,
    window_slot_id: window.slot_id,
    window_slot_version: window.version,
    stock_quantity_before_order: listing.stock?.quantity_available,
    stock_decrement_quantity: `${cartQuantity}.000`,
    order_id: order.data.order_id,
    first_order_line_id: firstOrderLineID,
  });
  await context.checkpoint();
  const replacementTasks = await customerBoundStaffTasks(
    context,
    "picker",
    customerClient,
    headers,
  );
  return findOrder(replacementTasks.data, order.data.order_id);
}

async function customerBoundStaffTasks(context, actor, _customerClient, headers) {
  const secrets = context.secrets;
  const client = new GoldenHTTPClient({
    origin: context.config.api_origin,
    secretStore: secrets,
    actor,
    dispatcher: context.dispatcher,
  });
  const pathname = actor === "picker"
    ? "/v1/picker/tasks"
    : "/v1/rider/delivery-tasks";
  return await client.request("GET", pathname, { headers, idempotent: false });
}

async function ensureDemoImmediateWindow(context, ownerClient, headers) {
  let serviceDate = context.run.identifiers.demo_picker_service_date;
  let startMinute = Number(context.run.identifiers.demo_picker_start_minute);
  const now = new Date();
  if (!demoImmediateWindowPlanUsable({
    serviceDate,
    localStartMinute: startMinute,
  }, now)) {
    const plan = demoImmediateWindowPlan(now);
    if (!plan) throw new Error("no immediately pickable demo window can be scheduled at this local time");
    serviceDate = plan.serviceDate;
    startMinute = plan.localStartMinute;
    context.run.identifiers.demo_picker_service_date = serviceDate;
    context.run.identifiers.demo_picker_start_minute = startMinute;
    await context.checkpoint();
  }
  const listed = await ownerClient.request(
    "GET",
    "/v1/operator/fulfilment-window-templates",
    { headers, idempotent: false },
  );
  const templates = operatorFulfilmentTemplateItems(listed.data);
  const exact = templates.find((template) =>
    template.mode === "delivery"
    && fulfilmentTemplateServiceDate(template.effective_from) === serviceDate
    && template.local_start_minute === startMinute
    && template.preparation_lead_minutes === 0
    && template.state === "enabled"
  );
  if (!exact) {
    const expectedVersion = templates
      .filter((template) =>
        template.mode === "delivery"
        && fulfilmentTemplateServiceDate(template.effective_from) === serviceDate)
      .reduce((maximum, template) => Math.max(maximum, Number(template.version) || 0), 0);
    await ownerClient.request(
      "POST",
      "/v1/operator/fulfilment-window-templates",
      {
        headers,
        idempotencyKey: goldenMutationKey(
          context,
          serviceDate,
          `demo-window-${startMinute}`,
        ),
        body: {
          mode: "delivery",
          state: "enabled",
          effective_from: serviceDate,
          local_start_minute: startMinute,
          capacity: 25,
          preparation_lead_minutes: 0,
          expected_version: expectedVersion,
        },
      },
    );
  }
  return { serviceDate, localStartMinute: startMinute };
}

export function demoImmediateWindowPlan(now) {
  const instant = now instanceof Date ? now : new Date(now);
  if (!Number.isFinite(instant.getTime())) throw new Error("demo window clock is invalid");
  for (let offsetMinutes = 55; offsetMinutes >= 5; offsetMinutes -= 1) {
    const candidate = new Date(instant.getTime() + offsetMinutes * 60_000);
    const parts = indiaDateTimeParts(candidate);
    const localStartMinute = parts.hour * 60 + parts.minute;
    if (localStartMinute <= 22 * 60) {
      return {
        serviceDate: `${parts.year}-${pad2(parts.month)}-${pad2(parts.day)}`,
        localStartMinute,
      };
    }
  }
  return null;
}

export function operatorFulfilmentTemplateItems(payload) {
  if (Array.isArray(payload)) return payload;
  if (!payload || typeof payload !== "object") return [];
  if (Array.isArray(payload.items)) return payload.items;
  if (Array.isArray(payload.templates)) return payload.templates;
  return [];
}

export function fulfilmentTemplateServiceDate(value) {
  const match = /^(\d{4}-\d{2}-\d{2})(?:T.*)?$/.exec(String(value ?? ""));
  return match?.[1] ?? "";
}

export function demoImmediateWindowPlanUsable(plan, now) {
  const instant = now instanceof Date ? now : new Date(now);
  const serviceDate = String(plan?.serviceDate ?? "");
  const localStartMinute = Number(plan?.localStartMinute);
  if (
    !Number.isFinite(instant.getTime())
    || !/^\d{4}-\d{2}-\d{2}$/.test(serviceDate)
    || !Number.isSafeInteger(localStartMinute)
    || localStartMinute < 0
    || localStartMinute > 22 * 60
  ) {
    return false;
  }
  const hour = Math.floor(localStartMinute / 60);
  const minute = localStartMinute % 60;
  const startsAt = Date.parse(
    `${serviceDate}T${pad2(hour)}:${pad2(minute)}:00+05:30`,
  );
  return (
    Number.isFinite(startsAt)
    && startsAt > instant.getTime()
    && startsAt - 60 * 60_000 <= instant.getTime()
  );
}

export function selectImmediatePickingWindow(windows, now, expectedPlan) {
  const instant = now instanceof Date ? now : new Date(now);
  return [...windows]
    .filter((window) =>
      window.local_service_date === expectedPlan.serviceDate
      && Number.isSafeInteger(window.version)
      && Date.parse(window.starts_at) > instant.getTime()
      && Date.parse(window.starts_at) - 60 * 60_000 <= instant.getTime()
      && Date.parse(window.cutoff_at) > instant.getTime())
    .sort((left, right) => Date.parse(left.starts_at) - Date.parse(right.starts_at))[0];
}

async function riderDelivery(context, client) {
  const headers = scopeHeaders(context.run);
  if (context.config.device_mode === "android") {
    const before = await client.request("GET", "/v1/rider/delivery-tasks", {
      headers,
      idempotent: false,
    });
    const task = findOrder(before.data, context.run.identifiers.order_id);
    const android = await androidFor(context, "rider-delivery", {
      steps: riderDeliveryAndroidSteps(
        context.config.android.stages["rider-delivery"].steps,
        task,
      ),
    });
    const readback = await client.request("GET", "/v1/rider/delivery-tasks", {
      headers,
      idempotent: false,
    });
    const completed = findOrder(readback.data, context.run.identifiers.order_id);
    if (completed.delivery_task_state !== "delivered" && completed.status !== "delivered") {
      throw new Error("rider Android flow did not reach delivered");
    }
    return {
      checks: {
        status: completed.status,
        cod_collected_paise: completed.cod_collected_paise,
        ...androidChecks(android),
      },
    };
  }
  const taskRead = await readStaffTasksWithSession(
    context,
    client,
    "rider",
    "rider_app",
    "rider_phone_e164",
    "/v1/rider/delivery-tasks",
    headers,
  );
  const tasks = taskRead.response;
  const task = findOrder(tasks.data, context.run.identifiers.order_id);
  let result = await orderAction(client, "rider", task.order_id, "rider_claim", headers);
  result = await orderAction(client, "rider", task.order_id, "rider_pickup", headers);
  result = await orderAction(client, "rider", task.order_id, "out_for_delivery", headers);
  result = await orderAction(client, "rider", task.order_id, "cod_collected", headers, { cod_paise: task.cod_due_paise });
  result = await orderAction(client, "rider", task.order_id, "delivered", headers);
  return {
    identifiers: { rider_actor_id: taskRead.actorID },
    checks: { status: result.status, cod_collected_paise: result.cod_collected_paise },
  };
}

async function customerFinalStatus(context, client) {
  const orders = await client.request("GET", "/v1/customer/orders", {
    headers: scopeHeaders(context.run),
    idempotent: false,
  });
  const order = findOrder(orders.data, context.run.identifiers.order_id);
  if (order.status !== "delivered") throw new Error("customer order did not reach delivered");
  const listing = await client.request(
    "GET",
    `/v1/catalog/listings/${context.run.identifiers.primary_listing_id}`,
    { headers: scopeHeaders(context.run), idempotent: false },
  );
  const finalStock = listing.data.listing?.stock?.quantity_available;
  const expectedStock = subtractFixedQuantity(
    context.run.identifiers.stock_quantity_before_order,
    context.run.identifiers.stock_decrement_quantity,
  );
  if (finalStock !== expectedStock) {
    throw new Error("final catalog stock did not reflect the admitted order quantity");
  }
  const android = await androidFor(context, "customer-final-status");
  return {
    checks: {
      status: order.status,
      final_stock_readback: "confirmed",
      final_stock_quantity: finalStock,
      stock_decrement_quantity:
        context.run.identifiers.stock_decrement_quantity,
      ...androidChecks(android),
    },
  };
}

async function login(context, client, actor, surface, phone, registerIfMissing) {
  const proofName = `${actor}.device-proof`;
  if (!await context.secrets.has(proofName)) {
    await context.secrets.write(
      proofName,
      `v1:${randomUUID()}:${randomBytes(32).toString("base64url")}`,
    );
  }
  const proof = await context.secrets.read(proofName);
  const sent = await sendOTPWhenInputReady(context, () =>
    client.request("POST", "/v1/auth/otp/send", {
      body: {
        phone_e164: phone,
        purpose: "login",
        register_if_missing: registerIfMissing,
        client_surface: surface,
      },
    }));
  const code = await otp(context);
  const verified = await client.request("POST", "/v1/auth/otp/verify", {
    body: {
      proof_flow_ref: sent.data.proof_flow_ref,
      phone_e164: phone,
      otp_code: code,
      device_binding_proof: proof,
      client_surface: surface,
      app_version: context.config.app_version ?? "1.0.0",
      runtime_version: context.config.runtime_version ?? "phase1-golden",
    },
  });
  if (!verified.data.identity_context?.actor_id) throw new Error(`${actor} OTP verification did not resolve an actor`);
  const session = await client.request("POST", "/v1/auth/session/context", {
    body: { client_surface: surface, device_binding_proof: proof },
  });
  return session.data;
}

async function readStaffTasksWithSession(
  context,
  client,
  actor,
  surface,
  phoneFileKey,
  pathname,
  headers,
) {
  let actorID = context.run.identifiers[`${actor}_actor_id`];
  try {
    return {
      response: await client.request("GET", pathname, { headers, idempotent: false }),
      actorID,
    };
  } catch (error) {
    if (!staffSessionRefreshRequired(error)) throw error;
  }
  const phone = await context.secrets.readPath(required(
    context.config.secret_files?.[phoneFileKey],
    `${actor} phone file`,
  ));
  if (context.config.mode === "demo") {
    const staff = requiredObject(context.config.staff, "config.staff");
    const provisioned = await context.worker.provisionStaffFresh(
      context.config.deployment,
      required(staff[`remote_${actor}_input_file`], `${actor} input`),
    );
    assertEqual(provisioned.tenant_id, context.run.identifiers.tenant_id, `${actor} tenant`);
    assertEqual(provisioned.store_id, context.run.identifiers.store_id, `${actor} store`);
    assertEqual(provisioned.outlet_id, context.run.identifiers.outlet_id, `${actor} outlet`);
    assertEqual(provisioned.role, actor, `${actor} role`);
    actorID = provisioned.actor_id;
    context.run.identifiers[`${actor}_actor_id`] = actorID;
  }
  const session = await login(context, client, actor, surface, phone, false);
  assertEqual(
    session.actor_id,
    actorID,
    `${actor} actor`,
  );
  assertEqual(session.tenant_id, context.run.identifiers.tenant_id, `${actor} tenant`);
  return {
    response: await client.request("GET", pathname, { headers, idempotent: false }),
    actorID,
  };
}

export function staffSessionRefreshRequired(error) {
  return new Set([
    "auth.identity_session_invalid",
    "auth.session_expired",
    "auth.session_invalid",
    "auth.session_missing",
  ]).has(error?.code);
}

async function otp(context) {
  if (context.config.mode === "demo") {
    return await context.secrets.readPath(required(context.config.secret_files?.demo_otp_code, "demo OTP code file"));
  }
  return await readMaskedOTP("Enter the current OTP (input hidden): ");
}

export async function sendOTPWhenInputReady(
  context,
  send,
  input = process.stdin,
  output = process.stdout,
) {
  if (context.config.mode === "production") requireMaskedOTPInput(input, output);
  return await send();
}

async function operatorWorkspace(client) {
  return (await client.request("GET", "/v1/operator/workspace", { idempotent: false })).data;
}

async function optionalStepUpHeader(context, headers) {
  if (context.config.authority?.operator_step_up_mode !== "totp") return headers;
  return {
    ...headers,
    "X-Step-Up-Token": await context.secrets.read("owner.step-up-token"),
  };
}

async function transferUpload(context, transfer, bytes, filename) {
  const url = new URL(transfer?.url);
  const allowed = new Set(context.config.allowed_transfer_origins ?? [new URL(context.config.api_origin).origin]);
  if (!allowed.has(url.origin)) throw new Error("upload transfer origin is not allowlisted");
  const form = new FormData();
  for (const [name, value] of Object.entries(transfer.fields ?? {})) form.append(name, String(value));
  form.append("file", new Blob([bytes]), filename);
  const response = await fetch(url, {
    method: "POST",
    body: form,
    redirect: "error",
    dispatcher: context.dispatcher,
  });
  if (![200, 201, 204].includes(response.status)) {
    const body = Buffer.from(await response.arrayBuffer());
    await context.secrets.write("diagnostic.upload-transfer-response", body.toString("utf8"));
    throw new Error(safeUploadTransferDiagnostic({
      status: response.status,
      server: response.headers.get("server"),
      pathname: url.pathname,
      body,
    }));
  }
}

export function safeUploadTransferDiagnostic({ status, server, pathname, body }) {
  const boundedBody = Buffer.from(body ?? []).subarray(0, 65_537);
  const bodyText = boundedBody.toString("utf8");
  const providerCode = /<Code>([A-Za-z0-9_.-]{1,64})<\/Code>/.exec(bodyText)?.[1];
  const allowedCodes = new Set([
    "AccessDenied",
    "EntityTooLarge",
    "InternalError",
    "InvalidArgument",
    "InvalidPolicyDocument",
    "MalformedPOSTRequest",
    "RequestTimeTooSkewed",
    "SignatureDoesNotMatch",
  ]);
  const serverClass = /nginx/i.test(server ?? "")
    ? "nginx"
    : /caddy/i.test(server ?? "")
      ? "caddy"
      : /seaweed/i.test(server ?? "")
        ? "seaweed"
        : "unknown";
  const pathClass = /\/zapna-private-uploads\/?$/.test(pathname ?? "")
    ? "upload_bucket"
    : "unexpected";
  const normalizedBody = bodyText.toLowerCase();
  const reasonClass = /(no such bucket|bucket (does not exist|not found)|cannot find bucket)/.test(normalizedBody)
    ? "bucket_missing"
    : /(bucket.{0,40}(mismatch|invalid)|invalid.{0,40}bucket)/.test(normalizedBody)
      ? "bucket_mismatch"
      : normalizedBody.includes("signature")
    ? "signature"
    : normalizedBody.includes("policy")
      ? "policy"
      : /(kms|openbao|transit|encrypt)/.test(normalizedBody)
        ? "encryption"
        : /(connect|timeout|no such host|network)/.test(normalizedBody)
          ? "upstream_transport"
          : /multipart|form field/.test(normalizedBody)
            ? "multipart"
            : normalizedBody.includes("bucket")
              ? "bucket"
              : "unknown";
  return [
    "upload transfer failed",
    `status=${Number(status) || 0}`,
    `server=${serverClass}`,
    `path=${pathClass}`,
    `provider_code=${allowedCodes.has(providerCode) ? providerCode : "unknown"}`,
    `reason=${reasonClass}`,
    `body_sha256=sha256:${sha256(Buffer.from(body ?? []))}`,
  ].join(" ");
}

export async function uploadProductImage(
  context,
  client,
  headers,
  imageFile,
  existingUploadID,
  onCreated = async () => {},
) {
  const bytes = await readFile(imageFile);
  let uploadID = existingUploadID;
  let state;
  if (uploadID) {
    state = (await client.request("GET", `/v1/uploads/${uploadID}`, {
      headers,
      idempotent: false,
    })).data;
  } else {
    const created = await client.request("POST", "/v1/uploads/product-images", {
      headers,
      body: {
        original_filename: path.basename(imageFile),
        content_type: context.config.inputs?.product_image_content_type ?? "image/png",
        size_bytes: bytes.length,
        sha256: sha256(bytes),
      },
    });
    uploadID = created.data.upload_id;
    await context.secrets.write(productImageTransferSecret(uploadID), JSON.stringify(created.data.transfer));
    await onCreated(uploadID);
    state = { state: "requested" };
  }
  if (state.state === "requested") {
    const transfer = JSON.parse(await context.secrets.read(productImageTransferSecret(uploadID)));
    await transferUpload(context, transfer, bytes, path.basename(imageFile));
    await client.request("POST", `/v1/uploads/${uploadID}/finalize`, { headers, body: {} });
  } else if (new Set(["uploaded", "finalize_pending"]).has(state.state)) {
    await client.request("POST", `/v1/uploads/${uploadID}/finalize`, { headers, body: {} });
  } else if (new Set(["cancelled", "failed_validation", "failed_processing", "quarantined", "deleted"]).has(state.state)) {
    throw new Error("resumable product-image upload reached a terminal failure state");
  }
  if (state.state !== "ready" || state.scan_state !== "clean") {
    await client.poll(
      `/v1/uploads/${uploadID}`,
      (data) => data.state === "ready" && data.scan_state === "clean",
      { headers, timeoutMs: context.config.timeouts?.upload_ms ?? 600_000 },
    );
  }
  await context.secrets.remove(productImageTransferSecret(uploadID));
  return uploadID;
}

function productImageTransferSecret(uploadID) {
  if (!/^[0-9a-f-]{36}$/.test(uploadID ?? "")) {
    throw new Error("product-image upload omitted its server-issued identifier");
  }
  return `product-image-transfer.${uploadID}`;
}

export async function readCatalogPreview(client, runID, headers, options = {}) {
  const rows = [];
  let cursor;
  let runVersion;
  let previewHash;
  let approvedDecisionSetHash;
  do {
    const query = new URLSearchParams({ limit: options.rows === false ? "1" : "200" });
    if (cursor) query.set("cursor", cursor);
    const page = await client.request("GET", `/v1/catalog-import/runs/${runID}/preview?${query}`, {
      headers,
      idempotent: false,
    });
    if (runVersion === undefined) {
      runVersion = page.data.run_version;
      previewHash = page.data.preview_hash;
      approvedDecisionSetHash = page.data.approved_decision_set_hash;
    } else if (runVersion !== page.data.run_version || previewHash !== page.data.preview_hash) {
      throw new Error("catalog preview authority changed during pagination");
    }
    rows.push(...page.data.rows);
    cursor = options.rows === false ? undefined : page.data.page?.next_cursor;
  } while (cursor);
  if (
    !Number.isSafeInteger(runVersion)
    || runVersion <= 0
    || !/^sha256:[a-f0-9]{64}$/.test(previewHash ?? "")
  ) {
    throw new Error("catalog preview omitted its authoritative version or hash");
  }
  if (options.rows !== false && (rows.length === 0 || rows.length > 10_000)) {
    throw new Error("catalog preview row count is outside the batch limit");
  }
  return { rows, runVersion, previewHash, approvedDecisionSetHash };
}

function catalogMutationKey(context, runID, action) {
  return sha256(`phase1-golden\0${context.run.run_id}\0${runID}\0${action}`);
}

function goldenMutationKey(context, resourceID, action) {
  return sha256(
    `phase1-golden\0${context.run.run_id}\0${resourceID}\0${action}`,
  );
}

function indiaDateTimeParts(value) {
  const formatter = new Intl.DateTimeFormat("en-CA", {
    timeZone: "Asia/Kolkata",
    year: "numeric",
    month: "2-digit",
    day: "2-digit",
    hour: "2-digit",
    minute: "2-digit",
    hourCycle: "h23",
  });
  const parts = Object.fromEntries(
    formatter.formatToParts(value)
      .filter((part) => part.type !== "literal")
      .map((part) => [part.type, Number(part.value)]),
  );
  if (
    !Number.isSafeInteger(parts.year)
    || !Number.isSafeInteger(parts.month)
    || !Number.isSafeInteger(parts.day)
    || !Number.isSafeInteger(parts.hour)
    || !Number.isSafeInteger(parts.minute)
  ) {
    throw new Error("India fulfilment-window clock could not be resolved");
  }
  return parts;
}

function pad2(value) {
  return String(value).padStart(2, "0");
}

export function buildReviewBatch(context, rows, resolved = {}) {
  const configuredMatches = context.config.inputs?.catalog_identity_matches ?? {};
  const matches = { ...configuredMatches, ...(resolved.matches ?? {}) };
  if (!matches || typeof matches !== "object" || Array.isArray(matches)) {
    throw new Error("catalog_identity_matches must be an object keyed by staged row id");
  }
  const creationFacts = context.config.inputs?.catalog_creation_facts ?? {};
  if (!creationFacts || typeof creationFacts !== "object" || Array.isArray(creationFacts)) {
    throw new Error("catalog_creation_facts must be an object keyed by item code");
  }
  const canonicalCreationFacts = {};
  for (const [itemCode, facts] of Object.entries(creationFacts)) {
    const canonical = canonicalItemCode(itemCode);
    if (!canonical || canonicalCreationFacts[canonical]) {
      throw new Error("catalog_creation_facts contains an empty or duplicate item code");
    }
    canonicalCreationFacts[canonical] = facts;
  }
  const rowIDs = new Set(rows.map((row) => row.coordinate?.staged_row_id));
  for (const rowID of Object.keys(matches)) {
    if (!rowIDs.has(rowID)) throw new Error("catalog identity match references an unknown preview row");
  }
  const eligible = rows.filter((row) =>
    row.issues?.length === 0
    && (row.duplicate_candidates?.length ?? 0) === 0
    && /^\d+\.000$/.test(row.candidate?.fields?.stock_quantity ?? "")
    && matches[row.coordinate?.staged_row_id]?.ambiguous !== true
  ).toSorted(comparePreviewRows);
  if (eligible.length === 0) throw new Error("catalog preview has no unambiguous parser-valid whole-pack rows");
  if (context.config.catalog_mode === "sampled" && eligible.length < 3) {
    throw new Error("sampled catalog mode requires at least three unambiguous safe rows");
  }
  const selected = context.config.catalog_mode === "sampled" ? eligible.slice(0, 3) : eligible;
  return {
    accepted: selected.map((row) => {
      const stagedRowID = row.coordinate.staged_row_id;
      const identitySelection = validateIdentitySelection(
        matches[stagedRowID] ?? createNewIdentitySelection(stagedRowID),
        stagedRowID,
      );
      const configuredFacts = canonicalCreationFacts[canonicalItemCode(row.candidate?.fields?.item_code)] ?? {};
      const approvedCandidate = catalogApprovedCandidate(
        row.candidate,
        { ...configuredFacts, ...(resolved.facts?.[stagedRowID] ?? {}) },
      );
      return {
        staged_row_id: stagedRowID,
        expected_row_version: row.decision_version,
        approved_candidate: approvedCandidate,
        observation: catalogRequestObservation(context, row),
        identity_selection: identitySelection,
      };
    }),
  };
}

function catalogApprovedCandidate(candidate, facts) {
  const fields = { ...(candidate?.fields ?? {}) };
  for (const field of ["product_name", "category_hint", "pack_size", "unit_of_measure"]) {
    const value = String(facts?.[field] ?? "").trim();
    if (!String(fields[field] ?? "").trim() && value) fields[field] = value;
  }
  for (const field of [
    "product_name",
    "category_hint",
    "catalog_kind",
    "pack_size",
    "unit_of_measure",
    "selling_price_paise",
    "stock_quantity",
  ]) {
    if (!String(fields[field] ?? "").trim()) {
      throw new Error(`catalog candidate requires ${field} for publication`);
    }
  }
  return { ...(candidate ?? {}), fields };
}

function canonicalItemCode(value) {
  return String(value ?? "").trim().toLowerCase();
}

function catalogReviewObservation(context, row) {
  const observedAt = context.config.inputs?.catalog_observed_at ?? context.run?.started_at;
  if (
    typeof observedAt !== "string"
    || Number.isNaN(Date.parse(observedAt))
    || new Date(observedAt).getTime() > Date.now()
  ) {
    throw new Error("catalog stock acceptance requires a fixed past observation timestamp");
  }
  const canonicalObservedAt = new Date(observedAt).toISOString();
  return {
    kind: "operator_attested",
    source_reference: "attestation:phase1-golden",
    original_value: canonicalObservedAt,
    timezone: "UTC",
    precision: "instant",
    evidence_hash: `sha256:${sha256(JSON.stringify({
      run_id: context.run.run_id,
      staged_row_id: row.coordinate.staged_row_id,
      workbook_sha256: context.run.identifiers.workbook_sha256,
      observed_at: canonicalObservedAt,
    }))}`,
  };
}

function catalogRequestObservation(context, row) {
  const existing = row.observation;
  if (!existing) return catalogReviewObservation(context, row);
  return {
    kind: existing.kind,
    source_reference: existing.source_reference,
    original_value: existing.original_value,
    timezone: existing.timezone,
    precision: existing.precision,
    evidence_hash: existing.evidence_hash,
  };
}

function validateIdentitySelection(value, stagedRowID) {
  if (!value || typeof value !== "object" || Array.isArray(value) || value.ambiguous === true) {
    throw new Error("catalog identity selection must be one exact binding");
  }
  if (value.binding_row_id !== stagedRowID) {
    throw new Error("catalog identity selection binding_row_id must match the preview row");
  }
  const normalized = { binding_row_id: stagedRowID };
  for (const kind of ["category", "product", "listing", "stock"]) {
    const request = value[kind];
    if (!request || typeof request !== "object" || Array.isArray(request)) {
      throw new Error(`catalog ${kind} identity selection is required`);
    }
    const disposition = request.disposition;
    const selectedID = String(request.selected_id ?? "").trim();
    const expectedVersion = Number(request.expected_version ?? 0);
    const renameIntent = String(request.rename_intent ?? "");
    const approvedName = String(request.approved_name ?? "").trim();
    if (disposition === "create_new") {
      if (selectedID || expectedVersion !== 0 || renameIntent !== "not_applicable" || approvedName) {
        throw new Error(`catalog ${kind} create_new identity fields are invalid`);
      }
    } else if (disposition === "existing") {
      if (!/^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/i.test(selectedID)) {
        throw new Error(`catalog ${kind} existing identity id is invalid`);
      }
      if (kind === "category" || kind === "product") {
        if (expectedVersion !== 0 || !["preserve", "rename_to_approved_display"].includes(renameIntent)) {
          throw new Error(`catalog ${kind} existing identity version or rename intent is invalid`);
        }
        if ((renameIntent === "preserve") === Boolean(approvedName)) {
          throw new Error(`catalog ${kind} approved name does not match rename intent`);
        }
      } else if (!Number.isSafeInteger(expectedVersion) || expectedVersion < 1 || renameIntent !== "not_applicable" || approvedName) {
        throw new Error(`catalog ${kind} existing identity version or rename fields are invalid`);
      }
    } else {
      throw new Error(`catalog ${kind} identity disposition is invalid`);
    }
    normalized[kind] = {
      disposition,
      selected_id: selectedID,
      expected_version: expectedVersion,
      rename_intent: renameIntent,
      approved_name: approvedName,
    };
  }
  return normalized;
}

function comparePreviewRows(left, right) {
  return String(left.coordinate?.source_sheet_name ?? "").localeCompare(String(right.coordinate?.source_sheet_name ?? ""))
    || Number(left.coordinate?.source_row_number ?? 0) - Number(right.coordinate?.source_row_number ?? 0)
    || String(left.coordinate?.staged_row_id ?? "").localeCompare(String(right.coordinate?.staged_row_id ?? ""))
    || String(left.coordinate?.row_sha256 ?? "").localeCompare(String(right.coordinate?.row_sha256 ?? ""));
}

function createNewIdentitySelection(stagedRowID) {
  const createNew = () => ({
    disposition: "create_new",
    selected_id: "",
    expected_version: 0,
    rename_intent: "not_applicable",
    approved_name: "",
  });
  return {
    binding_row_id: stagedRowID,
    category: createNew(),
    product: createNew(),
    listing: createNew(),
    stock: createNew(),
  };
}

async function orderAction(client, actor, orderID, action, headers, extra = {}) {
  return (await client.request("POST", `/v1/${actor}/orders/${orderID}/actions`, {
    headers,
    body: { action, ...extra },
  })).data;
}

async function androidFor(context, stageId, overrides = {}) {
  if (context.config.device_mode !== "android") return undefined;
  const app = context.config.android?.stages?.[stageId];
  if (!app) throw new Error(`Android golden steps are missing for ${stageId}`);
  const plan = {
    ...materializeAndroidStep(app, context.run.identifiers),
    ...overrides,
  };
  return await executeAndroidWhenInputReady(context, plan);
}

export async function executeAndroidWhenInputReady(
  context,
  plan,
  input = process.stdin,
  output = process.stdout,
) {
  if (context.config.mode === "production" && androidPlanMaySendOTP(plan)) {
    requireMaskedOTPInput(input, output);
  }
  return await context.android.execute(plan);
}

export function androidPlanMaySendOTP(plan) {
  return Array.isArray(plan?.steps) && plan.steps.some(
    (step) =>
      ["press", "press_if_present"].includes(step?.action)
      && /^id='golden-(?:customer|picker|rider)-send-code'$/.test(step?.selector ?? ""),
  );
}

function androidChecks(result) {
  if (!result) return {};
  return {
    android_actor: result.actor,
    android_package: result.package,
    android_outcome: result.outcome,
  };
}

export function customerAddressFormRoute(address) {
  const input = requiredObject(address, "customer address");
  const latitudeE7 = input.latitude_e7;
  const longitudeE7 = input.longitude_e7;
  if (
    !Number.isInteger(latitudeE7)
    || latitudeE7 < -900_000_000
    || latitudeE7 > 900_000_000
    || !Number.isInteger(longitudeE7)
    || longitudeE7 < -1_800_000_000
    || longitudeE7 > 1_800_000_000
  ) {
    throw new Error("customer address coordinates are invalid");
  }
  const addressLine1 = required(input.address_line_1, "customer address line");
  const city = required(input.city, "customer address city");
  const state = required(input.state, "customer address state");
  const postalCode = required(input.postal_code, "customer address postal code");
  const params = new URLSearchParams({
    placeName: addressLine1,
    area: `${city}, ${state}`,
    fullAddress: `${addressLine1}, ${city}, ${state} ${postalCode}`,
    addressLine1,
    city,
    state,
    postalCode,
    lat: String(latitudeE7 / 10_000_000),
    lng: String(longitudeE7 / 10_000_000),
    mode: "new",
  });
  return `/--/onboarding/address-details?${params}`;
}

function materializeAndroidStep(value, identifiers) {
  if (Array.isArray(value)) return value.map((item) => materializeAndroidStep(item, identifiers));
  if (value && typeof value === "object") {
    return Object.fromEntries(
      Object.entries(value).map(([key, item]) => [key, materializeAndroidStep(item, identifiers)]),
    );
  }
  if (typeof value !== "string") return value;
  return value.replaceAll(/\$\{([a-z0-9_]+)\}/gi, (_, name) => {
    const replacement = identifiers[name];
    if (typeof replacement !== "string" || replacement.trim() === "") {
      throw new Error(`Android golden selector requires identifier ${name}`);
    }
    return replacement;
  });
}

function findOrder(data, orderID) {
  const rows = Array.isArray(data) ? data : data?.orders ?? data?.tasks ?? [];
  const found = rows.find((entry) => entry.order_id === orderID);
  if (!found) throw new Error("golden order was not visible to the expected actor");
  return found;
}

function scopeHeaders(run) {
  return {
    "X-Zapna-Store-ID": run.identifiers.store_id,
    "X-Zapna-Outlet-ID": run.identifiers.outlet_id,
  };
}

export function terminalSuccess(state) {
  return ["complete", "completed", "ready", "review_ready", "staged", "succeeded"].includes(state);
}

export function subtractFixedQuantity(value, decrement) {
  const current = fixedQuantityThousandths(value);
  const removed = fixedQuantityThousandths(decrement);
  if (removed > current) throw new Error("stock decrement exceeds the pre-order quantity");
  const result = current - removed;
  return `${result / 1000n}.${String(result % 1000n).padStart(3, "0")}`;
}

function fixedQuantityThousandths(value) {
  if (typeof value !== "string" || !/^(?:0|[1-9]\d*)\.\d{3}$/.test(value)) {
    throw new Error("catalog stock quantity is not a fixed-scale server value");
  }
  const [whole, fractional] = value.split(".");
  return BigInt(whole) * 1000n + BigInt(fractional);
}

function assertEqual(actual, expected, label) {
  if (actual !== expected) throw new Error(`${label} did not match the server-issued identifier`);
}

function required(value, label) {
  if (typeof value !== "string" || value.trim() === "") throw new Error(`${label} is required`);
  return value;
}

function requiredObject(value, label) {
  if (!value || typeof value !== "object" || Array.isArray(value)) throw new Error(`${label} is required`);
  return value;
}
