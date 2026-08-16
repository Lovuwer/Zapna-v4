import { afterEach, describe, expect, it } from "vitest";
import {
  clearTransientOperatorSessionToken,
  readOperatorAuthToken,
  setTransientOperatorSessionToken
} from "./operator-auth-token";

afterEach(() => {
  clearTransientOperatorSessionToken();
  delete (globalThis as { __ZAPNA_OPERATOR_AUTH_TOKEN_SOURCE__?: unknown })
    .__ZAPNA_OPERATOR_AUTH_TOKEN_SOURCE__;
});

describe("operator auth token boundary", () => {
  it("keeps a native session token in process memory only", async () => {
    setTransientOperatorSessionToken(" opaque-session ");
    expect(await readOperatorAuthToken()).toBe("opaque-session");
    expect(globalThis.sessionStorage?.length ?? 0).toBe(0);
    expect(globalThis.localStorage?.length ?? 0).toBe(0);
  });

  it("prefers an accepted deployment host source", async () => {
    setTransientOperatorSessionToken("transient-session");
    (globalThis as {
      __ZAPNA_OPERATOR_AUTH_TOKEN_SOURCE__?: () => Promise<unknown>;
    }).__ZAPNA_OPERATOR_AUTH_TOKEN_SOURCE__ = async () => "host-session";
    expect(await readOperatorAuthToken()).toBe("host-session");
  });

  it("rejects an empty session token", () => {
    expect(() => setTransientOperatorSessionToken(" ")).toThrow(
      "operator_session_token_invalid"
    );
  });
});
