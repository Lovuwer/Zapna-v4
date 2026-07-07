import { createZapnaApiClient, type ZapnaApiClient } from "@zapna/api-client-ts";

export function createOwnerPortalApiClient(baseUrl: string): ZapnaApiClient {
  return createZapnaApiClient({ baseUrl });
}
