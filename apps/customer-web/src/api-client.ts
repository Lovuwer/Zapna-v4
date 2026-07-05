import { createZapnaApiClient, type ZapnaApiClient } from "@zapna/api-client-ts";

export function createCustomerWebApiClient(baseUrl: string): ZapnaApiClient {
  return createZapnaApiClient({ baseUrl });
}
