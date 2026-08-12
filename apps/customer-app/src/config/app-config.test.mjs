import assert from "node:assert/strict";
import { test } from "node:test";

test("customer app binds API and Kratos origins from the candidate environment", async () => {
  const previousAPI = process.env.EXPO_PUBLIC_ZAPNA_API_URL;
  const previousKratos = process.env.EXPO_PUBLIC_KRATOS_URL;
  process.env.EXPO_PUBLIC_ZAPNA_API_URL = "http://10.0.2.2:18080";
  process.env.EXPO_PUBLIC_KRATOS_URL = "http://10.0.2.2:14433";

  try {
    const imported = await import(`../../app.config.ts?candidate=${Date.now()}`);
    assert.equal(
      imported.default.expo.extra.zapna.apiBaseUrl,
      "http://10.0.2.2:18080"
    );
    assert.equal(
      imported.default.expo.extra.zapna.kratosPublicOrigin,
      "http://10.0.2.2:14433"
    );
  } finally {
    restore("EXPO_PUBLIC_ZAPNA_API_URL", previousAPI);
    restore("EXPO_PUBLIC_KRATOS_URL", previousKratos);
  }
});

function restore(name, value) {
  if (value === undefined) {
    delete process.env[name];
    return;
  }
  process.env[name] = value;
}
