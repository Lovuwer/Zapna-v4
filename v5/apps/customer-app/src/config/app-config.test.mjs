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


test("customer app defaults stay local instead of falling through to production", async () => {
  const previousAPI = process.env.EXPO_PUBLIC_ZAPNA_API_URL;
  const previousKratos = process.env.EXPO_PUBLIC_KRATOS_URL;
  delete process.env.EXPO_PUBLIC_ZAPNA_API_URL;
  delete process.env.EXPO_PUBLIC_KRATOS_URL;

  try {
    const imported = await import(`../../app.config.ts?local-defaults=${Date.now()}`);
    assert.equal(imported.default.expo.extra.zapna.apiBaseUrl, "http://127.0.0.1:3000");
    assert.equal(imported.default.expo.extra.zapna.kratosPublicOrigin, "http://127.0.0.1:4433");
    assert.doesNotMatch(JSON.stringify(imported.default.expo.extra.zapna), /https:\/\/(?:api|identity)\.zapna\.in/);
  } finally {
    restore("EXPO_PUBLIC_ZAPNA_API_URL", previousAPI);
    restore("EXPO_PUBLIC_KRATOS_URL", previousKratos);
  }
});
test("customer standalone builds bind the Android Maps key without exposing it in runtime extra", async () => {
  const previousMapsKey = process.env.GOOGLE_MAPS_ANDROID_API_KEY;
  process.env.GOOGLE_MAPS_ANDROID_API_KEY = "phase1-maps-key-fixture";

  try {
    const imported = await import(`../../app.config.ts?maps=${Date.now()}`);
    assert.equal(
      imported.default.expo.android.config.googleMaps.apiKey,
      "phase1-maps-key-fixture"
    );
    assert.doesNotMatch(
      JSON.stringify(imported.default.expo.extra),
      /phase1-maps-key-fixture/
    );
  } finally {
    restore("GOOGLE_MAPS_ANDROID_API_KEY", previousMapsKey);
  }
});

function restore(name, value) {
  if (value === undefined) {
    delete process.env[name];
    return;
  }
  process.env[name] = value;
}
