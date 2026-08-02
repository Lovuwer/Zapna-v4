import { describe, expect, it } from "vitest";
import { OperatorRuntimeConfigError, parseOperatorRuntimeConfig } from "./operator-runtime-config";

describe("operator runtime configuration", () => {
  it("normalizes only exact deployment origins", () => {
    const config = parseOperatorRuntimeConfig({ apiOrigin: "https://api.example.test/", authMode: "cookie", uploadStorageOrigins: ["https://storage.example.test/"], production: true });
    expect(config.apiOrigin).toBe("https://api.example.test");
    expect([...config.uploadStorageOrigins]).toEqual(["https://storage.example.test"]);
  });

  it("rejects production HTTP and malformed storage entries", () => {
    expect(() => parseOperatorRuntimeConfig({ apiOrigin: "http://api.example.test", authMode: "cookie", uploadStorageOrigins: ["https://storage.example.test"], production: true })).toThrow(OperatorRuntimeConfigError);
    expect(() => parseOperatorRuntimeConfig({ apiOrigin: "https://api.example.test", authMode: "cookie", uploadStorageOrigins: ["https://storage.example.test/path"], production: true })).toThrow(OperatorRuntimeConfigError);
  });

  it("rejects duplicate normalized origins and an unknown auth mode", () => {
    expect(() => parseOperatorRuntimeConfig({ apiOrigin: "https://api.example.test", authMode: "session", uploadStorageOrigins: ["https://storage.example.test"], production: true })).toThrow("auth_mode_invalid");
    expect(() => parseOperatorRuntimeConfig({ apiOrigin: "https://api.example.test", authMode: "cookie", uploadStorageOrigins: ["https://storage.example.test/", "https://storage.example.test"], production: true })).toThrow("upload_storage_origin_duplicate");
  });
});
