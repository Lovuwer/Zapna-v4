import { GenericContainer, Wait } from "testcontainers";
import { randomBytes } from "node:crypto";

const startedAt = new Date().toISOString();
const postgresPassword = randomBytes(24).toString("base64url");
const postgres = await new GenericContainer("postgres:16.8-alpine")
  .withEnvironment({
    POSTGRES_USER: "zapna_probe",
    POSTGRES_DB: "zapna_probe",
    POSTGRES_PASSWORD: postgresPassword,
  })
  .withWaitStrategy(Wait.forLogMessage("database system is ready to accept connections"))
  .start();

try {
  const toxiproxy = await new GenericContainer("ghcr.io/shopify/toxiproxy:2.12.0")
    .withExposedPorts(8474)
    .withWaitStrategy(Wait.forLogMessage("Starting Toxiproxy"))
    .start();
  try {
    console.log(JSON.stringify({
      schema_version: "v2-026.testcontainers-probe.v1",
      spec_id: "V2-026",
      result: "passed",
      started_at: startedAt,
      completed_at: new Date().toISOString(),
      containers: [
        { image: "postgres:16.8-alpine", network_exposed: false, password_auth: true },
        { image: "ghcr.io/shopify/toxiproxy:2.12.0", mapped_port: toxiproxy.getMappedPort(8474) },
      ],
    }, null, 2));
  } finally {
    await toxiproxy.stop();
  }
} finally {
  await postgres.stop();
}
