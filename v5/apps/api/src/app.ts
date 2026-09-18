import type { IncomingHttpHeaders } from "node:http";
import Fastify from "fastify";
import { createCatalogState, type CatalogState } from "./catalog-state.js";
import { registerCustomerCatalogRoutes } from "./customer-catalog.js";
import { registerMappingProfileRoutes } from "./mapping-profile.js";
import type { GtinReferenceLookup } from "./open-food-facts-reference.js";
import {
  registerProductImageryRoutes,
  type ProductImageProcessor,
} from "./product-imagery.js";
import {
  registerImportSnapshotRoutes,
  type ImportModule,
  type PilotAuthority,
  type PilotAuthorityProvider,
} from "./import-snapshot.js";

export {
  createMemoryImportModule,
  createPostgresImportModule,
  operatorWebOriginFromEnvironment,
  pilotAuthorityProviderFromEnvironment,
  type ImportModule,
  type ImportMappingInput,
  type PilotAuthority,
  type PilotAuthorityProvider,
} from "./import-snapshot.js";
export type { ProductImageProcessor } from "./product-imagery.js";
export {
  createGeminiProductImageProcessor,
  productImageProcessorFromEnvironment,
  PRODUCT_IMAGE_PROCESSING_POLICY,
} from "./product-imagery.js";
export {
  createCatalogState,
  createPostgresCatalogState,
  type CatalogState,
} from "./catalog-state.js";

export type MappingProfileAuthorizationInput = Readonly<{
  storeId: string;
  outletId: string;
  requiredCapabilities: readonly string[];
  headers: IncomingHttpHeaders;
}>;

export type MappingProfileAuthorizationResult =
  | Readonly<{ ok: true }>
  | Readonly<{
      ok: false;
      statusCode: 401 | 403 | 503;
      code: string;
      title: string;
    }>;

export type MappingProfileAuthorizer = (
  input: MappingProfileAuthorizationInput,
) => MappingProfileAuthorizationResult | Promise<MappingProfileAuthorizationResult>;

export type BuildAppOptions = Readonly<{
  authorizeMappingProfile?: MappingProfileAuthorizer;
  importModule?: ImportModule;
  pilotAuthorityProvider?: PilotAuthorityProvider;
  operatorWebOrigin?: string | null;
  catalogState?: CatalogState;
  gtinReferenceLookup?: GtinReferenceLookup;
  productImageProcessor?: ProductImageProcessor;
}>;

const MAPPING_PROFILE_CAPABILITIES = new Map<string, readonly string[]>([
  [
    "POST /api/v1/stores/:storeId/outlets/:outletId/operator/mapping-profile-proposals",
    ["mapping.run.create", "mapping.suggestion.review"],
  ],
  [
    "POST /api/v1/stores/:storeId/outlets/:outletId/operator/mapping-profiles",
    ["mapping.profile.create"],
  ],
  [
    "GET /api/v1/stores/:storeId/outlets/:outletId/operator/mapping-profiles/:mappingProfileId",
    ["mapping.profile.read"],
  ],
  [
    "GET /api/v1/stores/:storeId/outlets/:outletId/operator/import-snapshot-mapping",
    ["mapping.profile.read", "mapping.suggestion.review"],
  ],
  [
    "GET /api/v1/stores/:storeId/outlets/:outletId/operator/owner-import-session",
    ["mapping.profile.read", "mapping.suggestion.review"],
  ],
  [
    "POST /api/v1/stores/:storeId/outlets/:outletId/operator/owner-import-session/mapping-draft",
    ["mapping.suggestion.review"],
  ],
  [
    "POST /api/v1/stores/:storeId/outlets/:outletId/operator/source-sku-previews",
    ["catalog.import.validate"],
  ],
  [
    "POST /api/v1/stores/:storeId/outlets/:outletId/operator/catalog-enrichment-proposals",
    ["mapping.suggestion.review"],
  ],
  [
    "POST /api/v1/stores/:storeId/outlets/:outletId/operator/catalog-enrichment-proposals/:proposalId/review-attention",
    ["mapping.suggestion.review"],
  ],
  [
    "POST /api/v1/stores/:storeId/outlets/:outletId/operator/catalog-enrichment-proposals/:proposalId/accept-ready",
    ["mapping.suggestion.review"],
  ],
  [
    "POST /api/v1/stores/:storeId/outlets/:outletId/operator/catalog-publication-previews",
    ["catalog.import.validate"],
  ],
  [
    "POST /api/v1/stores/:storeId/outlets/:outletId/operator/catalog-publications",
    ["catalog.import.apply"],
  ],
  [
    "POST /api/v1/stores/:storeId/outlets/:outletId/operator/catalog-publications/:importId/rollback",
    ["catalog.import.apply"],
  ],
  [
    "POST /api/v1/stores/:storeId/outlets/:outletId/operator/product-image-proposals",
    ["catalog.import.validate"],
  ],
  [
    "GET /api/v1/stores/:storeId/outlets/:outletId/operator/product-images",
    ["catalog.import.validate"],
  ],
  [
    "GET /api/v1/stores/:storeId/outlets/:outletId/operator/product-images/:productId/original",
    ["catalog.import.validate"],
  ],
  [
    "POST /api/v1/stores/:storeId/outlets/:outletId/operator/product-image-proposals/:proposalId/accept",
    ["catalog.import.apply"],
  ],
]);

const denyMappingProfileAccess: MappingProfileAuthorizer = async () => ({
  ok: false,
  statusCode: 401,
  code: "auth.operator_required",
  title: "An authenticated operator session is required.",
});

function pilotMappingProfileAuthorizer(
  provider: PilotAuthorityProvider | undefined,
): MappingProfileAuthorizer {
  return async (input) => {
    let authority: PilotAuthority | null = null;
    try {
      authority = provider ? await provider() : null;
    } catch {
      authority = null;
    }
    if (!authority) return denyMappingProfileAccess(input);
    if (authority.storeId !== input.storeId || authority.outletId !== input.outletId) {
      return {
        ok: false,
        statusCode: 403,
        code: "auth.scope_forbidden",
        title: "This operator session does not own the requested store and outlet scope.",
      };
    }
    if (input.requiredCapabilities.some((capability) => !authority.capabilities.includes(capability))) {
      return {
        ok: false,
        statusCode: 403,
        code: "auth.capability_required",
        title: "This operator session does not have the required catalog capability.",
      };
    }
    return { ok: true };
  };
}

export function buildApp(options: BuildAppOptions = {}) {
  const app = Fastify({ logger: false });
  const authorizeMappingProfile = options.authorizeMappingProfile ??
    pilotMappingProfileAuthorizer(options.pilotAuthorityProvider);
  const catalogState = options.catalogState ?? createCatalogState();

  app.addHook("onClose", async () => {
    options.gtinReferenceLookup?.close();
    await options.importModule?.close();
    await catalogState.close();
  });

  app.addHook("preHandler", async (request, reply) => {
    const requiredCapabilities = MAPPING_PROFILE_CAPABILITIES.get(
      `${request.method} ${request.routeOptions.url}`,
    );
    if (!requiredCapabilities) return;

    const params = request.params as Partial<{ storeId: string; outletId: string }>;
    if (!params.storeId || !params.outletId) {
      return reply.code(400).send({
        code: "mapping.scope_required",
        title: "A store and outlet scope is required.",
      });
    }

    const authorization = await authorizeMappingProfile({
      storeId: params.storeId,
      outletId: params.outletId,
      requiredCapabilities,
      headers: request.headers,
    });
    if (!authorization.ok) {
      return reply.code(authorization.statusCode).send({
        code: authorization.code,
        title: authorization.title,
      });
    }
  });

  app.get("/health", async () => ({
    status: "ok",
    service: "zapna-v5-api",
  }));

  registerCustomerCatalogRoutes(app, catalogState);
  registerImportSnapshotRoutes(
    app,
    options.importModule,
    options.pilotAuthorityProvider,
    options.operatorWebOrigin,
  );
  registerMappingProfileRoutes(
    app,
    catalogState,
    options.gtinReferenceLookup,
    options.importModule,
    options.pilotAuthorityProvider,
  );
  registerProductImageryRoutes(app, catalogState, options.productImageProcessor);

  return app;
}
