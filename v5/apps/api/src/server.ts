import {
  buildApp,
  createPostgresCatalogState,
  createPostgresImportModule,
  operatorWebOriginFromEnvironment,
  pilotAuthorityProviderFromEnvironment,
  productImageProcessorFromEnvironment,
} from "./app.js";
import { openOpenFoodFactsReferenceIndex } from "./open-food-facts-reference.js";

const offIndexPath = process.env.ZAPNA_V5_OFF_INDEX_PATH?.trim();
const app = buildApp({
  catalogState: createPostgresCatalogState(),
  importModule: createPostgresImportModule(),
  pilotAuthorityProvider: pilotAuthorityProviderFromEnvironment(),
  operatorWebOrigin: operatorWebOriginFromEnvironment(),
  productImageProcessor: productImageProcessorFromEnvironment(),
  ...(offIndexPath ? { gtinReferenceLookup: openOpenFoodFactsReferenceIndex(offIndexPath) } : {}),
});
const port = Number(process.env.PORT ?? 3000);

await app.listen({ host: "0.0.0.0", port });
