"use client";

import React, { useEffect, useMemo, useState } from "react";
import type { components } from "@zapna/api-client-ts";
import {
  createOperatorDashboardApiClient,
  type OperatorDashboardApiClient,
  type OperatorFulfilmentWindowTemplate,
  type OperatorScope
} from "../api-client";
import { canUseCapability } from "../auth/operator-access";
import { ensureOperatorDeviceBindingProof } from "../auth/operator-device-binding";
import { readOperatorAuthToken } from "../auth/operator-auth-token";
import {
  bootstrapOperatorSession,
  newIdempotencyKey,
  type BootstrapResult,
  type DeviceBindingProofSource,
  type OperatorSession
} from "../auth/operator-session-bootstrap";
import {
  obtainOperatorStepUpProof,
  type StepUpProofEvidenceSource
} from "../auth/operator-step-up-coordinator";
import { useOperatorTotpEvidenceDialog } from "../auth/operator-totp-evidence-dialog";
import {
  createOperatorTotpApi,
  type OperatorTotpApi
} from "../auth/operator-totp-api";
import {
  parseOperatorApiRuntimeConfig,
  type OperatorApiRuntimeConfig
} from "../config/operator-runtime-config";

type RuntimeInput = Readonly<{
  apiOrigin?: unknown;
  authMode?: unknown;
  production?: unknown;
}>;
type Workspace = components["schemas"]["OperatorWorkspaceResponse"];
type CommercialConfiguration = components["schemas"]["CommercialConfigurationCurrentResponse"];
type ServiceabilityPolicy = components["schemas"]["OperatorServiceabilityPolicyResponse"];
type StoreSettings = components["schemas"]["OperatorStoreSettingsResponse"];

export type OperatorSettingsHostCallbacks = Readonly<{
  deviceBindingProofSource?: DeviceBindingProofSource;
  stepUpProofEvidenceSource?: StepUpProofEvidenceSource;
}>;

type SettingsState =
  | Readonly<{ kind: "loading" }>
  | Readonly<{ kind: "error"; message: string; retryable: boolean }>
  | Readonly<{
      kind: "ready";
      commercial: CommercialConfiguration;
      fulfilmentTemplates: OperatorFulfilmentWindowTemplate[];
      serviceability?: ServiceabilityPolicy;
      scope: OperatorScope;
      session: OperatorSession;
      storeSettings: StoreSettings;
      workspace: Workspace;
    }>;

export function OperatorSettingsRoute({
  runtimeInput,
  hostCallbacks: injectedHostCallbacks
}: {
  runtimeInput: RuntimeInput;
  hostCallbacks?: OperatorSettingsHostCallbacks;
}) {
  const [attempt, setAttempt] = useState(0);
  const [runtime] = useState<OperatorApiRuntimeConfig | null>(() => {
    try {
      return parseOperatorApiRuntimeConfig(runtimeInput);
    } catch {
      return null;
    }
  });
  const [bootstrap, setBootstrap] = useState<BootstrapResult | null>(null);
  const [state, setState] = useState<SettingsState>({ kind: "loading" });
  const hostCallbacks = useMemo(
    () => injectedHostCallbacks ?? readHostCallbacks(),
    [injectedHostCallbacks]
  );
  const transport = useMemo(() => {
    if (!runtime) return null;
    let api: ReturnType<typeof createOperatorDashboardApiClient>;
    const proofSource = hostCallbacks.deviceBindingProofSource ?? (
      runtime.authMode === "cookie"
        ? (signal?: AbortSignal) => ensureOperatorDeviceBindingProof(api, runtime.apiOrigin, signal)
        : missingDeviceBindingProofSource
    );
    api = createOperatorDashboardApiClient({
      baseUrl: runtime.apiOrigin,
      authMode: runtime.authMode,
      authToken: runtime.authMode === "bearer" ? readOperatorAuthToken : undefined,
      deviceBindingProof: proofSource
    });
    return {
      api,
      proofSource,
      totpApi: runtime.authMode === "cookie"
        ? createOperatorTotpApi({
            apiOrigin: runtime.apiOrigin,
            deviceBindingProof: proofSource
          })
        : undefined
    };
  }, [hostCallbacks.deviceBindingProofSource, runtime]);

  useEffect(() => {
    if (!transport) return;
    const lifecycle = new AbortController();
    setBootstrap(null);
    setState({ kind: "loading" });
    void bootstrapOperatorSession(transport.api, transport.proofSource, {
      requiredCapabilities: [
        "commercial.configuration.read",
        "fulfilment_windows.operator.read"
      ],
      signal: lifecycle.signal
    }).then(async (result) => {
      if (lifecycle.signal.aborted) return;
      setBootstrap(result);
      if (!result.ok) return;
      const workspaceResult = await transport.api.readOperatorWorkspace({
        signal: lifecycle.signal
      });
      if (lifecycle.signal.aborted) return;
      if (!workspaceResult.ok) {
        setState({
          kind: "error",
          message: workspaceResult.error.title,
          retryable: workspaceResult.error.retryable
        });
        return;
      }
      const workspace = workspaceResult.data;
      if (
        workspace.actor_id !== result.session.facts.actorId ||
        workspace.tenant_id !== result.session.facts.tenantId ||
        !canonicalUUID(workspace.store_id) ||
        !canonicalUUID(workspace.outlet_id)
      ) {
        setState({ kind: "error", message: "The authenticated workspace scope is invalid.", retryable: false });
        return;
      }
      const scope = { storeId: workspace.store_id, outletId: workspace.outlet_id };
      const [storeSettingsResult, commercialResult, fulfilmentResult, serviceabilityResult] = await Promise.all([
        transport.api.readOperatorStoreSettings({ signal: lifecycle.signal }),
        transport.api.readCurrentCommercialConfiguration({
          scope,
          signal: lifecycle.signal
        }),
        transport.api.listOperatorFulfilmentWindowTemplates({
          scope,
          pageSize: 100,
          signal: lifecycle.signal
        }),
        transport.api.readOutletServiceability({ signal: lifecycle.signal })
      ]);
      if (lifecycle.signal.aborted) return;
      if (!storeSettingsResult.ok) {
        setState({
          kind: "error",
          message: storeSettingsResult.error.title,
          retryable: storeSettingsResult.error.retryable
        });
        return;
      }
      if (!commercialResult.ok) {
        setState({
          kind: "error",
          message: commercialResult.error.title,
          retryable: commercialResult.error.retryable
        });
        return;
      }
      if (!fulfilmentResult.ok) {
        setState({
          kind: "error",
          message: fulfilmentResult.error.title,
          retryable: fulfilmentResult.error.retryable
        });
        return;
      }
      if (!serviceabilityResult.ok &&
        serviceabilityResult.error.code !== "serviceability.policy_unready") {
        setState({
          kind: "error",
          message: serviceabilityResult.error.title,
          retryable: serviceabilityResult.error.retryable
        });
        return;
      }
      if (
        storeSettingsResult.data.store_id !== scope.storeId ||
        storeSettingsResult.data.outlet_id !== scope.outletId ||
        (serviceabilityResult.ok &&
          (serviceabilityResult.data.store_id !== scope.storeId ||
            serviceabilityResult.data.outlet_id !== scope.outletId))
      ) {
        setState({ kind: "error", message: "The server returned a different settings scope.", retryable: false });
        return;
      }
      setState({
        kind: "ready",
        commercial: commercialResult.data,
        fulfilmentTemplates: fulfilmentResult.data.items,
        ...(serviceabilityResult.ok ? { serviceability: serviceabilityResult.data } : {}),
        scope,
        session: result.session,
        storeSettings: storeSettingsResult.data,
        workspace
      });
    }).catch((error) => {
      if (!lifecycle.signal.aborted && !isAbortError(error)) {
        setState({ kind: "error", message: "The operator settings service is unavailable.", retryable: true });
      }
    });
    return () => lifecycle.abort();
  }, [attempt, transport]);

  if (!runtime) {
    return <SettingsBoundary
      heading="Settings configuration is unavailable."
      copy="The deployment has not provided a valid operator API origin and authentication mode."
    />;
  }
  if (!bootstrap || state.kind === "loading") {
    return <SettingsBoundary
      heading="Confirming protected workspace"
      copy="Device binding, tenant membership, and settings-read capability are checked before store state is requested."
      loading
    />;
  }
  if (!bootstrap.ok) {
    return <SettingsBoundary
      heading="Operator settings are unavailable."
      copy={bootstrap.failure.code === "capability_denied"
        ? "This identity cannot read the pilot store configuration."
        : "The protected operator session could not be confirmed."}
      onRetry={bootstrap.failure.retryable ? () => setAttempt((value) => value + 1) : undefined}
    />;
  }
  if (state.kind === "error") {
    return <SettingsBoundary
      heading="Store configuration could not be loaded."
      copy={state.message}
      onRetry={state.retryable ? () => setAttempt((value) => value + 1) : undefined}
    />;
  }
  if (!transport) {
    return <SettingsBoundary
      heading="Settings transport is unavailable."
      copy="The generated client could not be composed."
    />;
  }
  return <OperatorSettingsView
    api={transport.api}
    initialCommercial={state.commercial}
    initialFulfilmentTemplates={state.fulfilmentTemplates}
    initialServiceability={state.serviceability}
    initialStoreSettings={state.storeSettings}
    scope={state.scope}
    session={state.session}
    stepUpEvidenceSource={hostCallbacks.stepUpProofEvidenceSource}
    totpApi={transport.totpApi}
    workspace={state.workspace}
  />;
}

export function OperatorSettingsView({
  api,
  initialCommercial,
  initialFulfilmentTemplates,
  initialServiceability,
  initialStoreSettings,
  scope,
  session,
  stepUpEvidenceSource,
  totpApi,
  workspace
}: {
  api: OperatorDashboardApiClient;
  initialCommercial: CommercialConfiguration;
  initialFulfilmentTemplates: OperatorFulfilmentWindowTemplate[];
  initialServiceability?: ServiceabilityPolicy;
  initialStoreSettings: StoreSettings;
  scope: OperatorScope;
  session: OperatorSession;
  stepUpEvidenceSource?: StepUpProofEvidenceSource;
  totpApi?: OperatorTotpApi;
  workspace: Workspace;
}) {
  const [commercial, setCommercial] = useState(initialCommercial);
  const [fulfilmentTemplates, setFulfilmentTemplates] = useState(initialFulfilmentTemplates);
  const [storeSettings, setStoreSettings] = useState(initialStoreSettings);
  const [serviceabilityVersion, setServiceabilityVersion] = useState(initialServiceability?.version ?? 0);
  const [notice, setNotice] = useState<string | null>(null);
  const [failure, setFailure] = useState<string | null>(null);
  const [busy, setBusy] = useState<"commercial" | "fulfilment" | "serviceability" | "store" | null>(null);
  const defaultTotp = useOperatorTotpEvidenceDialog(totpApi);
  const effectiveStepUpEvidenceSource = stepUpEvidenceSource ?? defaultTotp.evidenceSource;
  const canConfigureFulfilment = canUseCapability(session.access, "fulfilment_windows.owner.configure");
  const canUpdateStoreSettings = canUseCapability(session.access, "operator.owner");
  const canConfigureServiceability = canUseCapability(session.access, "operator.owner");
  const canActivateCommercial = canUseCapability(session.access, "commercial.configuration.activate");
  const fulfilmentDefaults = phase1FulfilmentWindowDefaults();

  async function submitFulfilmentTemplate(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!canConfigureFulfilment || busy) return;
    const form = new FormData(event.currentTarget);
    const localStartMinute = parseLocalMinute(form.get("windowStart"));
    const capacity = parseInteger(form.get("capacity"), 1, Number.MAX_SAFE_INTEGER);
    const preparationLeadMinutes = parseInteger(form.get("preparationLead"), 0, 1440);
    const effectiveFrom = requiredPattern(form.get("effectiveFrom"), /^\d{4}-\d{2}-\d{2}$/);
    if (
      localStartMinute === null ||
      capacity === null ||
      preparationLeadMinutes === null ||
      effectiveFrom === null
    ) {
      setFailure("Enter a valid start time, capacity, lead time, and effective date.");
      return;
    }
    const expectedVersion = expectedFulfilmentTemplateVersion(
      fulfilmentTemplates,
      effectiveFrom
    );
    setBusy("fulfilment");
    setFailure(null);
    setNotice(null);
    const result = await api.createOperatorFulfilmentWindowTemplate({
      scope,
      idempotencyKey: newIdempotencyKey(),
      body: {
        mode: "delivery",
        local_start_minute: localStartMinute,
        capacity,
        preparation_lead_minutes: preparationLeadMinutes,
        effective_from: effectiveFrom,
        state: "enabled",
        expected_version: expectedVersion
      }
    });
    setBusy(null);
    if (!result.ok) {
      setFailure(result.error.title);
      return;
    }
    setFulfilmentTemplates((current) => [...current, result.data]);
    setNotice(`Delivery window saved at server version ${result.data.version}.`);
  }

  async function submitStoreSettings(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!canUpdateStoreSettings || busy) return;
    const form = new FormData(event.currentTarget);
    const legalName = requiredText(form.get("legalName"), 160);
    const supportPhone = requiredPattern(form.get("supportPhone"), /^\+91[6-9]\d{9}$/);
    const addressLine1 = requiredText(form.get("addressLine1"), 180);
    const addressLine2 = optionalText(form.get("addressLine2"), 180);
    const city = requiredText(form.get("city"), 100);
    const stateName = requiredText(form.get("state"), 100);
    const postalCode = requiredPattern(form.get("postalCode"), /^\d{6}$/);
    const opensAt = requiredPattern(form.get("opensAt"), /^(?:[01]\d|2[0-3]):[0-5]\d$/);
    const closesAt = requiredPattern(form.get("closesAt"), /^(?:[01]\d|2[0-3]):[0-5]\d$/);
    if (
      legalName === null || supportPhone === null ||
      addressLine1 === null || addressLine2 === null ||
      city === null || stateName === null || postalCode === null ||
      opensAt === null || closesAt === null || opensAt === closesAt
    ) {
      setFailure("Enter a legal name, +91 support phone, Indian postal address, and distinct daily opening and closing times.");
      return;
    }
    setBusy("store");
    setFailure(null);
    setNotice(null);
    const result = await api.updateOperatorStoreSettings({
      body: {
        expected_version: storeSettings.version,
        legal_name: legalName,
        support_phone_e164: supportPhone,
        address_line_1: addressLine1,
        address_line_2: addressLine2,
        city,
        state: stateName,
        postal_code: postalCode,
        time_zone: "Asia/Kolkata",
        opens_at_local: opensAt,
        closes_at_local: closesAt
      },
      idempotencyKey: newIdempotencyKey()
    });
    setBusy(null);
    if (!result.ok) {
      setFailure(result.error.title);
      return;
    }
    if (result.data.store_id !== scope.storeId || result.data.outlet_id !== scope.outletId) {
      setFailure("The server returned a different store scope. No local success was recorded.");
      return;
    }
    setStoreSettings(result.data);
    setNotice(`Store details saved at version ${result.data.version}.`);
  }

  async function submitServiceability(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!canConfigureServiceability || busy) return;
    const form = new FormData(event.currentTarget);
    const latitude = parseCoordinateE7(form.get("latitude"), -90, 90);
    const longitude = parseCoordinateE7(form.get("longitude"), -180, 180);
    const radius = parseInteger(form.get("radius"), 100, 100_000);
    const version = parseInteger(form.get("version"), 0, Number.MAX_SAFE_INTEGER);
    if (latitude === null || longitude === null || radius === null || version === null) {
      setFailure("Enter valid coordinates, a radius from 100 to 100,000 metres, and the current policy version.");
      return;
    }
    setBusy("serviceability");
    setFailure(null);
    setNotice(null);
    const result = await api.configureOutletServiceability({
      body: {
        center_latitude_e7: latitude,
        center_longitude_e7: longitude,
        delivery_radius_meters: radius,
        expected_version: version
      },
      idempotencyKey: newIdempotencyKey()
    });
    setBusy(null);
    if (!result.ok) {
      setFailure(result.error.title);
      return;
    }
    if (result.data.store_id !== scope.storeId || result.data.outlet_id !== scope.outletId) {
      setFailure("The server returned a different outlet scope. No local success was recorded.");
      return;
    }
    setServiceabilityVersion(result.data.version);
    setNotice(`Delivery radius saved at policy version ${result.data.version}.`);
  }

  async function submitCommercial(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!canActivateCommercial || !effectiveStepUpEvidenceSource || busy) return;
    const form = new FormData(event.currentTarget);
    const minimum = parseRupeesToPaise(form.get("minimum"));
    const deliveryFee = parseRupeesToPaise(form.get("deliveryFee"));
    const freeThreshold = parseRupeesToPaise(form.get("freeThreshold"));
    if (minimum === null || deliveryFee === null || freeThreshold === null) {
      setFailure("Use non-negative INR amounts with no more than two decimal places.");
      return;
    }
    setBusy("commercial");
    setFailure(null);
    setNotice(null);
    const proof = await obtainOperatorStepUpProof(session, effectiveStepUpEvidenceSource, {
      actionKey: "commercial_configuration_activate",
      targetType: "commercial_configuration",
      targetId: commercialConfigurationTargetID(scope),
      expectedVersion: commercial.version
    });
    if (!proof) {
      setBusy(null);
      setFailure("Fresh step-up verification was not completed. Pricing was not changed.");
      return;
    }
    const result = await api.activateCommercialConfiguration({
      body: {
        delivery_fee_paise: deliveryFee,
        expected_version: commercial.version,
        free_delivery_subtotal_threshold_paise: freeThreshold,
        minimum_order_subtotal_paise: minimum
      },
      scope,
      idempotencyKey: newIdempotencyKey(),
      proof
    });
    setBusy(null);
    if (!result.ok) {
      setFailure(result.error.title);
      return;
    }
    setCommercial({ configured: true, ...result.data });
    setNotice(`Checkout pricing activated at version ${result.data.version}.`);
  }

  return <section className="settings-page">
    <header className="page-header">
      <div>
        <p className="eyebrow">Pilot supermarket setup</p>
        <h1>Store settings</h1>
        <p>Configure the one server-owned workspace used by catalogue, checkout, and fulfilment.</p>
      </div>
      <div className="header-meta"><strong>{workspace.name}</strong><br />{workspace.status}</div>
    </header>
    {(notice || failure) && <div className="state-banner" data-tone={failure ? "failure" : "success"} role={failure ? "alert" : "status"}>
      <div><strong>{failure ? "Configuration not changed" : "Server confirmed"}</strong><span>{failure ?? notice}</span></div>
    </div>}
    <div className="settings-grid">
      <article className="settings-card">
        <p className="eyebrow">Authenticated workspace</p>
        <h2>{workspace.name}</h2>
        <dl className="evidence-list">
          <div><dt>Store</dt><dd>{workspace.store_id}</dd></div>
          <div><dt>Outlet</dt><dd>{workspace.outlet_id}</dd></div>
          <div><dt>Status</dt><dd>{workspace.status}</dd></div>
        </dl>
      </article>
      <form className="settings-card settings-form" onSubmit={submitStoreSettings}>
        <div>
          <p className="eyebrow">Pilot outlet profile</p>
          <h2>Store details</h2>
          <p>These customer-facing facts are persisted by Core for this one authenticated outlet.</p>
        </div>
        <label>Legal name<input name="legalName" defaultValue={storeSettings.legal_name} maxLength={160} required /></label>
        <label>Support phone<input name="supportPhone" type="tel" defaultValue={storeSettings.support_phone_e164} placeholder="+919876543210" pattern="\+91[6-9][0-9]{9}" required /></label>
        <label>Address line 1<input name="addressLine1" defaultValue={storeSettings.address_line_1} maxLength={180} required /></label>
        <label>Address line 2 (optional)<input name="addressLine2" defaultValue={storeSettings.address_line_2 ?? ""} maxLength={180} /></label>
        <label>City<input name="city" defaultValue={storeSettings.city} maxLength={100} required /></label>
        <label>State<input name="state" defaultValue={storeSettings.state} maxLength={100} required /></label>
        <label>PIN code<input name="postalCode" inputMode="numeric" defaultValue={storeSettings.postal_code} pattern="[0-9]{6}" required /></label>
        <label>Opens at<input name="opensAt" type="time" defaultValue={storeSettings.opens_at_local} required /></label>
        <label>Closes at<input name="closesAt" type="time" defaultValue={storeSettings.closes_at_local} required /></label>
        <p className="settings-version">Asia/Kolkata · Server version {storeSettings.version}</p>
        <button className="action-button" type="submit" disabled={!canUpdateStoreSettings || busy !== null}>
          {busy === "store" ? "Saving store details…" : "Save store details"}
        </button>
        {!canUpdateStoreSettings && <p className="error-note">Only the pilot owner can change store details.</p>}
      </form>
      <form className="settings-card settings-form" onSubmit={submitServiceability}>
        <div>
          <p className="eyebrow">Delivery boundary</p>
          <h2>Serviceability radius</h2>
          <p>Use the confirmed outlet pin. Customers remain unserviceable until this policy is accepted by Core.</p>
        </div>
        <label>Latitude<input name="latitude" inputMode="decimal" defaultValue={formatCoordinateE7(initialServiceability?.center_latitude_e7)} placeholder="9.5940000" required /></label>
        <label>Longitude<input name="longitude" inputMode="decimal" defaultValue={formatCoordinateE7(initialServiceability?.center_longitude_e7)} placeholder="76.5238000" required /></label>
        <label>Radius in metres<input name="radius" inputMode="numeric" defaultValue={initialServiceability?.delivery_radius_meters ?? 5000} required /></label>
        <label>Current policy version<input name="version" inputMode="numeric" value={serviceabilityVersion} onChange={(event) => setServiceabilityVersion(Number(event.target.value))} required /></label>
        <button className="action-button" type="submit" disabled={!canConfigureServiceability || busy !== null}>
          {busy === "serviceability" ? "Saving radius…" : "Save delivery radius"}
        </button>
        {!canConfigureServiceability && <p className="error-note">Only the pilot owner can change the outlet radius.</p>}
      </form>
      <form className="settings-card settings-form" onSubmit={submitFulfilmentTemplate}>
        <div>
          <p className="eyebrow">Delivery schedule</p>
          <h2>Fulfilment windows</h2>
          <p>Create one 2-hour delivery window. Deferred fulfilment modes and custom durations remain hidden for Phase 1.</p>
        </div>
        <label>Window starts<input name="windowStart" type="time" defaultValue={fulfilmentDefaults.localStartTime} required /></label>
        <label>Order capacity<input name="capacity" inputMode="numeric" defaultValue="10" required /></label>
        <label>Preparation lead (minutes)<input name="preparationLead" inputMode="numeric" defaultValue={fulfilmentDefaults.preparationLeadMinutes} required /></label>
        <label>Effective from<input name="effectiveFrom" type="date" defaultValue={fulfilmentDefaults.effectiveFrom} required /></label>
        <button className="action-button" type="submit" disabled={!canConfigureFulfilment || busy !== null}>
          {busy === "fulfilment" ? "Creating delivery window…" : "Create delivery window"}
        </button>
        {!canConfigureFulfilment && <p className="error-note">Only the pilot owner can configure delivery windows.</p>}
        {fulfilmentTemplates.length === 0 ? (
          <p className="settings-version">No server delivery windows configured.</p>
        ) : (
          <dl className="evidence-list" aria-label="Configured delivery windows">
            {fulfilmentTemplates.map((template) => (
              <div key={`${template.template_id}:${template.version}`}>
                <dt>{minuteLabel(template.local_start_minute)}–{minuteLabel(template.local_start_minute + 120)}</dt>
                <dd>ID {template.template_id} · version {template.version} · {template.state}</dd>
              </div>
            ))}
          </dl>
        )}
      </form>
      <form className="settings-card settings-form" onSubmit={submitCommercial}>
        <div>
          <p className="eyebrow">Checkout policy</p>
          <h2>Order pricing</h2>
          <p>Amounts are entered in INR and sent to Core as exact integer paise.</p>
        </div>
        <label>Minimum order (INR)<input name="minimum" inputMode="decimal" defaultValue={formatPaiseInput(commercial.minimum_order_subtotal_paise)} required /></label>
        <label>Delivery fee (INR)<input name="deliveryFee" inputMode="decimal" defaultValue={formatPaiseInput(commercial.delivery_fee_paise)} required /></label>
        <label>Free delivery from (INR)<input name="freeThreshold" inputMode="decimal" defaultValue={formatPaiseInput(commercial.free_delivery_subtotal_threshold_paise)} required /></label>
        <p className="settings-version">Server version {commercial.version}</p>
        <button className="action-button" type="submit" disabled={!canActivateCommercial || !effectiveStepUpEvidenceSource || busy !== null}>
          {busy === "commercial" ? "Verifying and activating…" : "Activate checkout pricing"}
        </button>
        {!canActivateCommercial && <p className="error-note">This identity cannot activate checkout pricing.</p>}
        {canActivateCommercial && !effectiveStepUpEvidenceSource && <p className="error-note">Fresh staff step-up is unavailable in this host. Pricing remains read-only.</p>}
      </form>
    </div>
    {defaultTotp.dialog}
  </section>;
}

function requiredText(input: FormDataEntryValue | null, maximumLength: number): string | null {
  if (typeof input !== "string") return null;
  const value = input.trim();
  return value.length >= 1 && value.length <= maximumLength ? value : null;
}

function optionalText(input: FormDataEntryValue | null, maximumLength: number): string | null {
  if (typeof input !== "string") return null;
  const value = input.trim();
  return value.length <= maximumLength ? value : null;
}

function requiredPattern(input: FormDataEntryValue | null, pattern: RegExp): string | null {
  if (typeof input !== "string") return null;
  const value = input.trim();
  return pattern.test(value) ? value : null;
}

export function parseRupeesToPaise(input: FormDataEntryValue | null): number | null {
  if (typeof input !== "string" || !/^(0|[1-9]\d*)(?:\.(\d{1,2}))?$/.test(input.trim())) return null;
  const [rupees, fraction = ""] = input.trim().split(".");
  const paise = Number(rupees) * 100 + Number(fraction.padEnd(2, "0"));
  return Number.isSafeInteger(paise) ? paise : null;
}

export function parseCoordinateE7(input: FormDataEntryValue | null, minimum: number, maximum: number): number | null {
  if (typeof input !== "string" || !/^-?\d+(?:\.\d{1,7})?$/.test(input.trim())) return null;
  const value = Number(input);
  const scaled = Math.round(value * 10_000_000);
  return Number.isSafeInteger(scaled) && value >= minimum && value <= maximum ? scaled : null;
}

function formatCoordinateE7(value?: number): string {
  if (value === undefined) return "";
  return (value / 10_000_000).toFixed(7).replace(/\.?0+$/, "");
}

function parseInteger(input: FormDataEntryValue | null, minimum: number, maximum: number): number | null {
  if (typeof input !== "string" || !/^(0|[1-9]\d*)$/.test(input.trim())) return null;
  const value = Number(input);
  return Number.isSafeInteger(value) && value >= minimum && value <= maximum ? value : null;
}

function parseLocalMinute(input: FormDataEntryValue | null): number | null {
  const value = requiredPattern(input, /^(?:[01]\d|2[0-3]):[0-5]\d$/);
  if (value === null) return null;
  const [hour, minute] = value.split(":").map(Number);
  return hour * 60 + minute;
}

function minuteLabel(value: number): string {
  const wrapped = value % (24 * 60);
  return `${String(Math.floor(wrapped / 60)).padStart(2, "0")}:${String(wrapped % 60).padStart(2, "0")}`;
}

export function expectedFulfilmentTemplateVersion(
  templates: OperatorFulfilmentWindowTemplate[],
  effectiveFrom: string
): number {
  return templates.reduce(
    (latest, template) => template.mode === "delivery" &&
      template.effective_from.slice(0, 10) === effectiveFrom
      ? Math.max(latest, template.version)
      : latest,
    0
  );
}

function nextIndiaDate(now = new Date()): string {
  const parts = new Intl.DateTimeFormat("en-CA", {
    timeZone: "Asia/Kolkata",
    year: "numeric",
    month: "2-digit",
    day: "2-digit"
  }).formatToParts(new Date(now.getTime() + 24 * 60 * 60 * 1000));
  const value = Object.fromEntries(parts.map((part) => [part.type, part.value]));
  return `${value.year}-${value.month}-${value.day}`;
}

function phase1FulfilmentWindowDefaults(now = new Date()) {
  const parts = new Intl.DateTimeFormat("en-CA", {
    timeZone: "Asia/Kolkata",
    year: "numeric",
    month: "2-digit",
    day: "2-digit",
    hour: "2-digit",
    minute: "2-digit",
    hourCycle: "h23"
  }).formatToParts(now);
  const value = Object.fromEntries(parts.map((part) => [part.type, part.value]));
  const currentMinute = Number(value.hour) * 60 + Number(value.minute);
  const localStartMinute = Math.ceil((currentMinute + 30) / 5) * 5;
  if (localStartMinute <= 22 * 60) {
    return {
      effectiveFrom: `${value.year}-${value.month}-${value.day}`,
      localStartTime: minuteLabel(localStartMinute),
      preparationLeadMinutes: 10
    };
  }
  return {
    effectiveFrom: nextIndiaDate(now),
    localStartTime: "10:00",
    preparationLeadMinutes: 10
  };
}

function commercialConfigurationTargetID(scope: OperatorScope): string {
  return `commercial-configuration-v1:${scope.storeId}:${scope.outletId}`;
}

function formatPaiseInput(value?: number): string {
  return ((value ?? 0) / 100).toFixed(2);
}

function canonicalUUID(value: string): boolean {
  return /^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/.test(value);
}

function SettingsBoundary({
  heading,
  copy,
  loading = false,
  onRetry
}: {
  heading: string;
  copy: string;
  loading?: boolean;
  onRetry?: () => void;
}) {
  return <section className="boundary-message" role={loading ? undefined : "alert"} aria-live={loading ? "polite" : undefined}>
    <p className="eyebrow">Operator settings</p>
    <h1>{heading}</h1>
    <p>{copy}</p>
    {loading && <div className="loading-line" />}
    {onRetry && <button type="button" onClick={onRetry}>Retry settings</button>}
  </section>;
}

function readHostCallbacks(): OperatorSettingsHostCallbacks {
  const host = (globalThis as { __ZAPNA_OPERATOR_SETTINGS_HOST__?: unknown }).__ZAPNA_OPERATOR_SETTINGS_HOST__;
  if (!isRecord(host)) return {};
  return {
    ...(typeof host.deviceBindingProofSource === "function"
      ? { deviceBindingProofSource: host.deviceBindingProofSource as DeviceBindingProofSource }
      : {}),
    ...(typeof host.stepUpProofEvidenceSource === "function"
      ? { stepUpProofEvidenceSource: host.stepUpProofEvidenceSource as StepUpProofEvidenceSource }
      : {})
  };
}

async function missingDeviceBindingProofSource(): Promise<string> {
  throw new Error("device_binding_proof_source_missing");
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null && !Array.isArray(value);
}

function isAbortError(error: unknown): boolean {
  return error instanceof DOMException && error.name === "AbortError";
}
