import {
  buildApp,
  createPostgresCatalogState,
  productImageProcessorFromEnvironment,
} from "./app.js";
import { openOpenFoodFactsReferenceIndex } from "./open-food-facts-reference.js";
import { createProtectedOperatorRuntimeBridgeFromEnvironment } from "./protected-operator-runtime.js";

const offIndexPath = process.env.ZAPNA_V5_OFF_INDEX_PATH?.trim();
const protectedOperatorRuntime = createProtectedOperatorRuntimeBridgeFromEnvironment();
const app = buildApp({
  authorizeMappingProfile: protectedOperatorRuntime.authorizeMappingProfile,
  sourceSkuPreviewBackend: protectedOperatorRuntime.sourceSkuPreviewBackend,
  catalogState: createPostgresCatalogState(),
  productImageProcessor: productImageProcessorFromEnvironment(),
  ...(offIndexPath ? { gtinReferenceLookup: openOpenFoodFactsReferenceIndex(offIndexPath) } : {}),
});
const port = Number(process.env.PORT ?? 3000);

await app.listen({ host: "0.0.0.0", port });
