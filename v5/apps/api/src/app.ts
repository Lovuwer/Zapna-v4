import type { IncomingHttpHeaders } from "node:http";
import Fastify, { type FastifyReply } from "fastify";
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

const FIRST_CATALOG_CORS_ROUTES = new Set([
  "POST /api/v1/stores/:storeId/outlets/:outletId/operator/mapping-profile-proposals",
  "POST /api/v1/stores/:storeId/outlets/:outletId/operator/mapping-profiles",
  "GET /api/v1/stores/:storeId/outlets/:outletId/operator/import-snapshot-mapping",
  "POST /api/v1/stores/:storeId/outlets/:outletId/operator/source-sku-previews",
  "GET /api/v1/stores/:storeId/outlets/:outletId/operator/owner-import-session",
  "POST /api/v1/stores/:storeId/outlets/:outletId/operator/catalog-enrichment-proposals",
  "POST /api/v1/stores/:storeId/outlets/:outletId/operator/catalog-enrichment-proposals/:proposalId/review-attention",
  "POST /api/v1/stores/:storeId/outlets/:outletId/operator/catalog-enrichment-proposals/:proposalId/accept-ready",
  "POST /api/v1/stores/:storeId/outlets/:outletId/operator/catalog-publication-previews",
  "POST /api/v1/stores/:storeId/outlets/:outletId/operator/catalog-publications",
]);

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

function rejectFirstCatalogCors(
  headers: IncomingHttpHeaders,
  reply: FastifyReply,
  operatorWebOrigin: string | null | undefined,
): boolean {
  const origin = scalarHeader(headers.origin);
  if (!origin) return false;
  if (!operatorWebOrigin) {
    reply.code(503).send({
      code: "mapping.operator_origin_unavailable",
      title: "The configured Operator browser origin is unavailable.",
    });
    return true;
  }
  if (origin !== operatorWebOrigin) {
    reply.code(403).send({
      code: "mapping.operator_origin_not_allowed",
      title: "This browser origin is not allowed to use the pilot mapping flow.",
    });
    return true;
  }
  reply.header("access-control-allow-origin", operatorWebOrigin);
  reply.header("vary", "Origin");
  return false;
}

function rejectBrowserAuthorityHeaders(
  headers: Readonly<Record<string, unknown>>,
  reply: FastifyReply,
): boolean {
  if (
    headers["x-zapna-actor-id"] === undefined &&
    headers["x-zapna-store-id"] === undefined &&
    headers["x-zapna-outlet-id"] === undefined
  ) return false;
  reply.code(400).send({
    code: "pilot_authority.browser_scope_not_allowed",
    title: "Pilot actor and supermarket scope are configured by the server.",
  });
  return true;
}

function scalarHeader(value: string | string[] | undefined): string | null {
  return typeof value === "string" && value.trim() !== "" ? value.trim() : null;
}

export function buildApp(options: BuildAppOptions = {}) {
  const app = Fastify({ logger: false });
  const authorizeMappingProfile = options.authorizeMappingProfile ??
    pilotMappingProfileAuthorizer(options.pilotAuthorityProvider);
  const catalogState = options.catalogState ?? createCatalogState();

  const firstCatalogPreflight = async (
    request: { headers: IncomingHttpHeaders },
    reply: FastifyReply,
  ) => {
    if (rejectFirstCatalogCors(request.headers, reply, options.operatorWebOrigin)) return;
    const requestedMethod = scalarHeader(request.headers["access-control-request-method"])?.toUpperCase();
    if (requestedMethod !== "GET" && requestedMethod !== "POST") {
      return reply.code(405).send({
        code: "mapping.cors_method_not_allowed",
        title: "This browser mapping method is not allowed.",
      });
    }
    const requestedHeaders = (scalarHeader(request.headers["access-control-request-headers"]) ?? "")
      .split(",")
      .map((value) => value.trim().toLowerCase())
      .filter(Boolean);
    if (requestedHeaders.some((header) => header !== "content-type")) {
      return reply.code(403).send({
        code: "mapping.cors_header_not_allowed",
        title: "This browser mapping header is not allowed.",
      });
    }
    reply.header("access-control-allow-methods", "GET, POST, OPTIONS");
    reply.header("access-control-allow-headers", "content-type");
    reply.header("access-control-max-age", "600");
    return reply.code(204).send();
  };
  app.options("/api/v1/stores/:storeId/outlets/:outletId/operator/mapping-profile-proposals", firstCatalogPreflight);
  app.options("/api/v1/stores/:storeId/outlets/:outletId/operator/mapping-profiles", firstCatalogPreflight);
  app.options("/api/v1/stores/:storeId/outlets/:outletId/operator/import-snapshot-mapping", firstCatalogPreflight);
  app.options("/api/v1/stores/:storeId/outlets/:outletId/operator/source-sku-previews", firstCatalogPreflight);
  app.options("/api/v1/stores/:storeId/outlets/:outletId/operator/owner-import-session", firstCatalogPreflight);
  app.options("/api/v1/stores/:storeId/outlets/:outletId/operator/catalog-enrichment-proposals", firstCatalogPreflight);
  app.options("/api/v1/stores/:storeId/outlets/:outletId/operator/catalog-enrichment-proposals/:proposalId/review-attention", firstCatalogPreflight);
  app.options("/api/v1/stores/:storeId/outlets/:outletId/operator/catalog-enrichment-proposals/:proposalId/accept-ready", firstCatalogPreflight);
  app.options("/api/v1/stores/:storeId/outlets/:outletId/operator/catalog-publication-previews", firstCatalogPreflight);
  app.options("/api/v1/stores/:storeId/outlets/:outletId/operator/catalog-publications", firstCatalogPreflight);

  app.addHook("onClose", async () => {
    options.gtinReferenceLookup?.close();
    await options.importModule?.close();
    await catalogState.close();
  });

  app.addHook("preHandler", async (request, reply) => {
    const routeKey = `${request.method} ${request.routeOptions.url}`;
    if (FIRST_CATALOG_CORS_ROUTES.has(routeKey)) {
      if (rejectFirstCatalogCors(request.headers, reply, options.operatorWebOrigin)) return;
      if (rejectBrowserAuthorityHeaders(request.headers, reply)) return;
    }
    const requiredCapabilities = MAPPING_PROFILE_CAPABILITIES.get(routeKey);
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
