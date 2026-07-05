import { createZapnaApiClient, type ZapnaApiClient } from "@zapna/api-client-ts";

export function createOperatorDashboardApiClient(baseUrl: string): ZapnaApiClient {
  return createZapnaApiClient({ baseUrl });
}
