import { randomBytes, randomUUID } from "node:crypto";
import { readFile } from "node:fs/promises";
import path from "node:path";
import { GoldenHTTPClient } from "./http.mjs";
import { readMaskedOTP } from "./prompt.mjs";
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
    "customer-browse-cart": () => customerBrowseCart(context, client("customer")),
    "cod-order-admission": () => admitCODOrder(context, client("customer")),
    "operator-order-observation": () => observeOrder(context, client("owner")),
    "picker-fulfilment": () => pickerFulfilment(context, client("picker")),
    "rider-delivery": () => riderDelivery(context, client("rider")),
    "customer-final-status": () => customerFinalStatus(context, client("customer")),
  };
  return operations;
}

async function candidateRuntime(context) {
  const lifecycle = await context.worker.ensureRunning();
  const deployment = context.config.deployment;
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
  const started = await owner.request("POST", "/v1/owner/signup/start", {
    body: {
      invite_secret: inviteSecret,
      owner_phone_e164: phone,
      client_surface: "operator_web",
    },
  });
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
  let profile;
  if (context.config.inputs?.create_mapping_profile !== false) {
    profile = (await client.request("POST", `/v1/mapping/runs/${mapping.data.mapping_run_id}/profiles`, {
      headers,
      body: { mapping_run_id: mapping.data.mapping_run_id },
    })).data.profile;
  }
  const importRunID = randomUUID();
  const catalog = await client.request("POST", "/v1/catalog-import/runs", {
    headers,
    body: {
      import_run_id: importRunID,
      parse_run_id: created.data.parse_run_id,
      parse_run_version: parsed.data.version,
      stock_mutation_mode: context.config.inputs?.stock_mutation_mode ?? "apply_stock",
      ...(profile ? { mapping_profile: { profile_id: profile.profile_id, version: profile.version } } : {}),
    },
  });
  const rowsFile = required(context.config.secret_files?.catalog_validate_rows, "catalog validation rows file");
  const rows = JSON.parse(await readFile(rowsFile, "utf8"));
  if (!Array.isArray(rows) || rows.length === 0 || rows.length > 10_000) {
    throw new Error("catalog validation rows must contain between 1 and 10,000 rows");
  }
  const validated = await client.request("POST", `/v1/catalog-import/runs/${importRunID}/validate`, {
    headers,
    maxBytes: 8 * 1024 * 1024,
    body: {
      expected_run_version: catalog.data.version,
      parse_run_id: created.data.parse_run_id,
      parse_run_version: parsed.data.version,
      stock_mutation_mode: context.config.inputs?.stock_mutation_mode ?? "apply_stock",
      rows,
      ...(profile ? { mapping_profile: { profile_id: profile.profile_id, version: profile.version } } : {}),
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
      ...(profile ? { mapping_profile_id: profile.profile_id, mapping_profile_version: profile.version } : {}),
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
  const runID = context.run.identifiers.import_run_id;
  const preview = await readCatalogPreview(client, runID, headers);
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
        },
      }
    : await client.request("POST", `/v1/catalog-import/runs/${runID}/review-batches`, {
        headers,
        maxBytes: 8 * 1024 * 1024,
        idempotencyKey: catalogMutationKey(context, runID, "review-batch"),
        body: {
          expected_run_version: preview.runVersion,
          expected_preview_hash: preview.previewHash,
          accepted_rows: buildReviewBatch(context, preview.rows).accepted,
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
    approval_evidence_ref: `golden-run:${context.run.run_id}`,
  };
  let approved;
  try {
    approved = await client.request("POST", `/v1/catalog-import/runs/${runID}/approve`, {
      headers,
      idempotencyKey: catalogMutationKey(context, runID, "approve"),
      body: approvalBody,
    });
  } catch (error) {
    if (
      context.config.authority?.operator_step_up_mode !== "recent_session"
      || !recentSessionRefreshRequired(error)
    ) {
      throw error;
    }
    await refreshOwnerSession(context, client);
    approved = await client.request("POST", `/v1/catalog-import/runs/${runID}/approve`, {
      headers,
      idempotencyKey: catalogMutationKey(context, runID, "approve-after-refresh"),
      body: approvalBody,
    });
  }
  context.run.identifiers.import_run_version = approved.data.run_version;
  context.run.identifiers.apply_ledger_id = approved.data.apply_ledger_id;
  const approvedRun = await client.request("GET", `/v1/catalog-import/runs/${runID}`, {
    headers,
    idempotent: false,
  });
  const applyInput = requiredObject(
    approvedRun.data.action_coordinates?.apply,
    "server catalog apply coordinates",
  );
  assertEqual(applyInput.apply_ledger_id, approved.data.apply_ledger_id, "catalog apply ledger");
  assertEqual(applyInput.expected_run_version, approved.data.run_version, "catalog approved version");
  const applied = await client.request("POST", `/v1/catalog-import/runs/${runID}/apply`, {
    headers,
    idempotencyKey: catalogMutationKey(context, runID, "apply"),
    body: {
      ...applyInput,
    },
  });
  const confirmation = await client.poll(
    `/v1/operator/imports/${runID}/published-confirmation`,
    (data) => data.confirmation_state === "confirmed",
    { headers, timeoutMs: context.config.timeouts?.publish_ms ?? 600_000 },
  );
  return {
    identifiers: {
      import_run_version: applied.data.run_version,
      apply_ledger_id: approved.data.apply_ledger_id,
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

async function publishImages(context, clientFor) {
  const owner = clientFor("owner");
  const customer = clientFor("customer");
  const headers = scopeHeaders(context.run);
  const page = await owner.request("GET", "/v1/operator/catalog/listings?limit=200", { headers, idempotent: false });
  const listings = page.data.listings ?? [];
  const selected = listings.slice(0, context.config.inputs?.publish_listing_count ?? 3);
  if (selected.length === 0) throw new Error("no operator catalog listings were published");
  const imageFile = context.config.secret_files?.product_image;
  for (const listing of selected) {
    let current = listing;
    if (imageFile && !listing.primary_image_ref) {
      const upload = await uploadProductImage(context, owner, headers, imageFile);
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
    if (current.visibility_state !== "visible") {
      current = (await owner.request("POST", `/v1/operator/catalog/listings/${listing.listing_id}/visibility`, {
        headers,
        body: {
          store_id: context.run.identifiers.store_id,
          outlet_id: context.run.identifiers.outlet_id,
          listing_id: listing.listing_id,
          action: "publish",
          reason_code: "golden_runner",
          expected_listing_version: current.version,
        },
      })).data.listing;
    }
  }
  const customerPage = await customer.request("GET", "/v1/catalog/listings?limit=200", { headers, idempotent: false });
  const visible = customerPage.data.listings ?? [];
  if (visible.length < selected.length) throw new Error("customer catalog did not expose the published sample");
  return {
    identifiers: { primary_listing_id: selected[0].listing_id, published_listing_count: selected.length },
    checks: { customer_visible_count: visible.length, images_ready: selected.every((item) => Boolean(item.primary_image_ref) || !imageFile) },
  };
}

async function customerSession(context, clientFor) {
  const phone = await context.secrets.readPath(required(context.config.secret_files?.customer_phone_e164, "customer phone file"));
  const session = await login(context, clientFor("customer"), "customer", "customer_app", phone, true);
  const android = await androidFor(context, "customer-session");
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
    android = await androidFor(context, "customer-address");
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

async function customerBrowseCart(context, client) {
  const headers = scopeHeaders(context.run);
  const catalog = await client.request("GET", "/v1/catalog/listings?limit=50", { headers, idempotent: false });
  const listing = (catalog.data.listings ?? []).find((entry) => entry.listing_id === context.run.identifiers.primary_listing_id)
    ?? catalog.data.listings?.[0];
  if (!listing) throw new Error("customer catalog is empty");
  const android = context.config.device_mode === "android"
    ? await androidFor(context, "customer-browse-cart")
    : undefined;
  const current = await client.request("GET", "/v1/customer/cart", { headers, idempotent: false });
  const cart = context.config.device_mode === "android"
    ? current
    : await client.request("PUT", "/v1/customer/cart", {
      headers,
      body: { expected_version: current.data.version, lines: [{ listing_id: listing.listing_id, quantity: "1.000" }] },
    });
  const lines = cart.data.lines ?? [];
  if (!lines.some((line) => line.listing_id === listing.listing_id)) {
    throw new Error("customer cart readback did not contain the Android-selected listing");
  }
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
  return {
    identifiers: {
      cart_id: cart.data.cart_id,
      cart_version: cart.data.version,
      quote_id: quote.data.quote_id,
      window_slot_id: window.slot_id,
      window_slot_version: window.version,
      stock_quantity_before_order: listing.stock?.quantity_available,
    },
    checks: {
      cart_state: cart.data.state,
      subtotal_paise: cart.data.subtotal_paise,
      payment_method: "cod",
      ...androidChecks(android),
    },
  };
}

async function admitCODOrder(context, client) {
  let order;
  let android;
  if (context.config.device_mode === "android") {
    android = await androidFor(context, "cod-order-admission");
    const readback = await client.request("GET", "/v1/customer/orders", {
      headers: scopeHeaders(context.run),
      idempotent: false,
    });
    order = (readback.data.orders ?? readback.data ?? [])[0];
    if (!order?.order_id) throw new Error("COD Android flow did not create an order");
  } else {
    order = (await client.request("POST", "/v1/customer/orders", {
      headers: scopeHeaders(context.run),
      body: { quote_id: context.run.identifiers.quote_id },
    })).data;
  }
  return {
    identifiers: { order_id: order.order_id },
    checks: { status: order.status, cod_due_paise: order.cod_due_paise, ...androidChecks(android) },
  };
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

async function pickerFulfilment(context, client) {
  const headers = scopeHeaders(context.run);
  if (context.config.device_mode === "android") {
    const android = await androidFor(context, "picker-fulfilment");
    const readback = await client.request("GET", "/v1/picker/tasks", { headers, idempotent: false });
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
  const tasks = await client.request("GET", "/v1/picker/tasks", { headers, idempotent: false });
  const task = findOrder(tasks.data, context.run.identifiers.order_id);
  let result = await orderAction(client, "picker", task.order_id, "picker_claim", headers);
  for (const line of task.lines ?? []) {
    result = await orderAction(client, "picker", task.order_id, "line_picked", headers, { order_line_id: line.order_line_id });
  }
  result = await orderAction(client, "picker", task.order_id, "pack", headers);
  return { checks: { status: result.status, task_state: result.task_state } };
}

async function riderDelivery(context, client) {
  const headers = scopeHeaders(context.run);
  if (context.config.device_mode === "android") {
    const android = await androidFor(context, "rider-delivery");
    const readback = await client.request("GET", "/v1/rider/delivery-tasks", { headers, idempotent: false });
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
  const tasks = await client.request("GET", "/v1/rider/delivery-tasks", { headers, idempotent: false });
  const task = findOrder(tasks.data, context.run.identifiers.order_id);
  let result = await orderAction(client, "rider", task.order_id, "rider_claim", headers);
  result = await orderAction(client, "rider", task.order_id, "rider_pickup", headers);
  result = await orderAction(client, "rider", task.order_id, "out_for_delivery", headers);
  result = await orderAction(client, "rider", task.order_id, "cod_collected", headers, { cod_paise: task.cod_due_paise });
  result = await orderAction(client, "rider", task.order_id, "delivered", headers);
  return { checks: { status: result.status, cod_collected_paise: result.cod_collected_paise } };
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
    "1.000",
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
      stock_decrement_quantity: "1.000",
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
  const sent = await client.request("POST", "/v1/auth/otp/send", {
    body: {
      phone_e164: phone,
      purpose: "login",
      register_if_missing: registerIfMissing,
      client_surface: surface,
    },
  });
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

async function otp(context) {
  if (context.config.mode === "demo") {
    return await context.secrets.readPath(required(context.config.secret_files?.demo_otp_code, "demo OTP code file"));
  }
  return await readMaskedOTP("Enter the current OTP (input hidden): ");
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
  if (![200, 201, 204].includes(response.status)) throw new Error(`upload transfer failed with HTTP ${response.status}`);
}

async function uploadProductImage(context, client, headers, imageFile) {
  const bytes = await readFile(imageFile);
  const created = await client.request("POST", "/v1/uploads/product-images", {
    headers,
    body: {
      original_filename: path.basename(imageFile),
      content_type: context.config.inputs?.product_image_content_type ?? "image/png",
      size_bytes: bytes.length,
      sha256: sha256(bytes),
    },
  });
  await transferUpload(context, created.data.transfer, bytes, path.basename(imageFile));
  await client.request("POST", `/v1/uploads/${created.data.upload_id}/finalize`, { headers, body: {} });
  await client.poll(
    `/v1/uploads/${created.data.upload_id}`,
    (data) => data.state === "ready" && data.scan_state === "clean",
    { headers, timeoutMs: context.config.timeouts?.upload_ms ?? 600_000 },
  );
  return created.data.upload_id;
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

export function buildReviewBatch(context, rows) {
  const matches = context.config.inputs?.catalog_identity_matches ?? {};
  if (!matches || typeof matches !== "object" || Array.isArray(matches)) {
    throw new Error("catalog_identity_matches must be an object keyed by staged row id");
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
    accepted: selected.map((row) => ({
      staged_row_id: row.coordinate.staged_row_id,
      expected_row_version: row.decision_version,
      approved_candidate: row.candidate,
      observation: row.observation ?? catalogReviewObservation(context, row),
      identity_selection: validateIdentitySelection(
        matches[row.coordinate.staged_row_id] ?? createNewIdentitySelection(row.coordinate.staged_row_id),
        row.coordinate.staged_row_id,
      ),
    })),
  };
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

async function androidFor(context, stageId) {
  if (context.config.device_mode !== "android") return undefined;
  const app = context.config.android?.stages?.[stageId];
  if (!app) throw new Error(`Android golden steps are missing for ${stageId}`);
  return await context.android.execute(materializeAndroidStep(app, context.run.identifiers));
}

function androidChecks(result) {
  if (!result) return {};
  return {
    android_actor: result.actor,
    android_package: result.package,
    android_outcome: result.outcome,
  };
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

function terminalSuccess(state) {
  return ["complete", "completed", "ready", "succeeded"].includes(state);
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
