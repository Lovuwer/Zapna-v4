import {
  buildApp as buildProductionApp,
  type BuildAppOptions,
} from "./app.js";
import {
  decorateSourceSkuPreviewBackend,
  type SourceSkuPreviewBackend,
} from "./source-sku-preview.js";

export * from "./app.js";
export type { SourceSkuPreviewBackend } from "./source-sku-preview.js";

export function buildApp(
  options: BuildAppOptions & Readonly<{
    sourceSkuPreviewBackend?: SourceSkuPreviewBackend;
  }> = {},
) {
  const {
    sourceSkuPreviewBackend,
    ...productionOptions
  } = options;
  const app = buildProductionApp(productionOptions);
  decorateSourceSkuPreviewBackend(app, sourceSkuPreviewBackend);
  return app;
}
