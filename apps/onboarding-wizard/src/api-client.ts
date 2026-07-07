import { createZapnaApiClient, type ZapnaApiClient } from "@zapna/api-client-ts";

export function createOnboardingWizardApiClient(baseUrl: string): ZapnaApiClient {
  return createZapnaApiClient({ baseUrl });
}
