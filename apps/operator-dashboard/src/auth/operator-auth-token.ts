let transientSessionToken: string | null = null;

export function setTransientOperatorSessionToken(token: string): void {
  const value = token.trim();
  if (value === "") throw new Error("operator_session_token_invalid");
  transientSessionToken = value;
}

export function clearTransientOperatorSessionToken(): void {
  transientSessionToken = null;
}

export async function readOperatorAuthToken(): Promise<string | null> {
  const source = (globalThis as {
    __ZAPNA_OPERATOR_AUTH_TOKEN_SOURCE__?: () => Promise<unknown>;
  }).__ZAPNA_OPERATOR_AUTH_TOKEN_SOURCE__;
  if (typeof source === "function") {
    const token = await source();
    if (typeof token === "string" && token.trim() !== "") return token.trim();
  }
  return transientSessionToken;
}
