import Fastify from "fastify";
import { registerCustomerCatalogRoutes } from "./customer-catalog.js";

export function buildApp() {
  const app = Fastify({ logger: false });

  app.get("/health", async () => ({
    status: "ok",
    service: "zapna-v5-api",
  }));

  registerCustomerCatalogRoutes(app);

  return app;
}
