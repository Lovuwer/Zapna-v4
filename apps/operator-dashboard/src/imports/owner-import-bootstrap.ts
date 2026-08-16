import type { OperatorDashboardApiClient, OperatorScope } from "../api-client";
import {
  bootstrapOperatorSession,
  type BootstrapResult,
  type DeviceBindingProofSource
} from "../auth/operator-session-bootstrap";
import { OPERATOR_IMPORT_WORKSPACE_CAPABILITIES } from "../auth/operator-access";

export type OwnerImportBootstrapResult =
  | Readonly<{ bootstrap: Extract<BootstrapResult, { ok: true }>; scope: OperatorScope }>
  | Readonly<{ bootstrap: Extract<BootstrapResult, { ok: false }> }>;

export async function bootstrapOwnerImport(
  api: OperatorDashboardApiClient,
  deviceProofSource: DeviceBindingProofSource,
  signal?: AbortSignal
): Promise<OwnerImportBootstrapResult> {
  const bootstrap = await bootstrapOperatorSession(api, deviceProofSource, {
    signal,
    requiredCapabilities: OPERATOR_IMPORT_WORKSPACE_CAPABILITIES
  });
  if (!bootstrap.ok) return { bootstrap };

  const shell = await api.readOperatorWorkspace({ signal });
  if (!shell.ok) {
    return {
      bootstrap: {
        ok: false,
        failure: {
          code: shell.error.code.startsWith("auth.") ? "session_invalid" : "dependency_unready",
          retryable: shell.error.retryable
        }
      }
    };
  }

  if (
    !isNonEmpty(shell.data.store_id) ||
    !isNonEmpty(shell.data.outlet_id) ||
    shell.data.tenant_id !== bootstrap.session.facts.tenantId ||
    shell.data.actor_id !== bootstrap.session.facts.actorId
  ) {
    return {
      bootstrap: {
        ok: false,
        failure: { code: "session_invalid", retryable: false }
      }
    };
  }

  return {
    bootstrap,
    scope: {
      storeId: shell.data.store_id,
      outletId: shell.data.outlet_id
    }
  };
}

function isNonEmpty(value: string): boolean {
  return value.trim() !== "";
}
