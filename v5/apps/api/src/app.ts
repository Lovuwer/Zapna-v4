import Fastify from "fastify";
import { registerCustomerCatalogRoutes } from "./customer-catalog.js";

export function buildApp() {
  const app = Fastify({ logger: false });

  app.get("/health", async () => ({
    status: "ok",
    service: "zapna-v5-api",
  }));

  registerCustomerCatalogRoutes(app);

  app.post(
    "/api/v1/stores/:storeId/outlets/:outletId/operator/mapping-profile-proposals",
    async (request, reply) => {
      const body = request.body as { aiSampleDisclosureAcknowledged?: unknown } | undefined;
      if (body?.aiSampleDisclosureAcknowledged !== true) {
        return reply.code(400).send({
          code: "mapping.ai_disclosure_required",
          title: "Review the AI-assisted setup disclosure before continuing.",
        });
      }

      return reply.code(501).send({
        code: "mapping.review_not_implemented",
        title: "Mapping review is not available yet.",
      });
    },
  );

  return app;
}
