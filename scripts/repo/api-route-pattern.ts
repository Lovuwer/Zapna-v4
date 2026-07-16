const HTTP_METHOD_NAMES = new Set(["get", "put", "post", "delete", "options", "head", "patch", "trace"]);
const CANONICAL_LITERAL_SEGMENT = /^[a-z][a-z0-9_-]*$/;
const CANONICAL_PARAMETER_SEGMENT = /^\{[a-z][a-z0-9_]*\}$/;
const CANONICAL_SPECIAL_SEGMENTS = new Set(["_meta", ".well-known", "jwks.json", "openapi.json"]);

export const CANONICAL_API_MAJOR = 1;

export function isHTTPMethod(method) {
  return typeof method === "string" && HTTP_METHOD_NAMES.has(method.toLowerCase());
}

export function isCanonicalVersionedAPIPathTemplate(path) {
  if (typeof path !== "string" || !path.startsWith(`/v${CANONICAL_API_MAJOR}/`)) {
    return false;
  }

  const segments = path.slice(`/v${CANONICAL_API_MAJOR}/`.length).split("/");
  return segments.length > 0 && segments.every((segment) =>
    segment.length > 0 && (
      CANONICAL_LITERAL_SEGMENT.test(segment) ||
      CANONICAL_PARAMETER_SEGMENT.test(segment) ||
      CANONICAL_SPECIAL_SEGMENTS.has(segment)
    ));
}

export function parseCanonicalHTTPRoutePattern(routePattern) {
  if (typeof routePattern !== "string") return null;
  const match = /^([A-Z]+) (\S+)$/.exec(routePattern);
  if (!match || !isHTTPMethod(match[1]) || !isCanonicalVersionedAPIPathTemplate(match[2])) {
    return null;
  }
  return { method: match[1], path: match[2] };
}
