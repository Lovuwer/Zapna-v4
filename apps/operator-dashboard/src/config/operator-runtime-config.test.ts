import { describe, expect, it } from "vitest";
import {
  OperatorRuntimeConfigError,
  parseOperatorApiRuntimeConfig,
  parseOperatorLoginRuntimeConfig,
  parseOperatorRuntimeConfig
} from "./operator-runtime-config";

describe("operator runtime configuration", () => {
  it("normalizes only exact deployment origins", () => {
    const config = parseOperatorRuntimeConfig({ apiOrigin: "https://api.example.test/", authMode: "cookie", uploadStorageOrigins: ["https://storage.example.test/"], production: true });
    expect(config.apiOrigin).toBe("https://api.example.test");
    expect([...config.uploadStorageOrigins]).toEqual(["https://storage.example.test"]);
  });

  it("does not make read-only operator surfaces depend on upload storage configuration", () => {
    expect(parseOperatorApiRuntimeConfig({
      apiOrigin: "https://api.example.test/",
      authMode: "cookie",
      production: true
    })).toEqual({
      apiOrigin: "https://api.example.test",
      authMode: "cookie",
      production: true
    });
  });

  it("rejects production HTTP and malformed storage entries", () => {
    expect(() => parseOperatorRuntimeConfig({ apiOrigin: "http://api.example.test", authMode: "cookie", uploadStorageOrigins: ["https://storage.example.test"], production: true })).toThrow(OperatorRuntimeConfigError);
    expect(() => parseOperatorRuntimeConfig({ apiOrigin: "https://api.example.test", authMode: "cookie", uploadStorageOrigins: ["https://storage.example.test/path"], production: true })).toThrow(OperatorRuntimeConfigError);
  });

  it("rejects duplicate normalized origins and an unknown auth mode", () => {
    expect(() => parseOperatorRuntimeConfig({ apiOrigin: "https://api.example.test", authMode: "session", uploadStorageOrigins: ["https://storage.example.test"], production: true })).toThrow("auth_mode_invalid");
    expect(() => parseOperatorRuntimeConfig({ apiOrigin: "https://api.example.test", authMode: "cookie", uploadStorageOrigins: ["https://storage.example.test/", "https://storage.example.test"], production: true })).toThrow("upload_storage_origin_duplicate");
  });

  it("accepts an exact HTTPS Kratos origin only for browser-cookie login", () => {
    expect(parseOperatorLoginRuntimeConfig({
      authMode: "cookie",
      kratosPublicOrigin: "https://identity.example.test/",
      production: true
    })).toEqual({
      authMode: "cookie",
      kratosPublicOrigin: "https://identity.example.test",
      production: true
    });
    expect(() => parseOperatorLoginRuntimeConfig({
      authMode: "bearer",
      kratosPublicOrigin: "https://identity.example.test",
      production: true
    })).toThrow("login_auth_mode_requires_cookie");
    expect(() => parseOperatorLoginRuntimeConfig({
      authMode: "cookie",
      kratosPublicOrigin: "http://identity.example.test",
      production: true
    })).toThrow("kratos_public_origin_must_use_https");
  });
});
