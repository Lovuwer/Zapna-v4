import { createZapnaApiClient, type ZapnaApiClient } from "@zapna/api-client-ts";

export function createAdminDashboardApiClient(baseUrl: string): ZapnaApiClient {
  return createZapnaApiClient({ baseUrl });
}
