export const OLD_GENERATED_CLIENT_SNAPSHOT = {
  package_name: "@zapna/api-client-ts",
  package_version: "1.0.0",
  generated_client_snapshot: true,
  api_major: 1,
  generated_core_sha256: "sha256:81a2df961a24fe624a9a6561019fea8212cdb2657bd2c62b6e5692eb47c61b2b",
  public_exports: [
    "API_CLIENT_VERSION",
    "createZapnaApiClient",
    "metadataFromResponse",
    "blockKindForStatus",
  ],
  exercised_behaviors: [
    "unknown_optional_response_fields",
    "new_optional_request_defaults",
    "deprecated_route_headers",
    "sunset_route_problems",
    "blocked_client_problems",
  ],
};

export const API_CLIENT_VERSION = "1.0.0";

export function createZapnaApiClient({ baseUrl, fetch }) {
  return {
    GET: (path) => request({ baseUrl, fetch, method: "GET", path }),
    POST: (path, init = {}) => request({ baseUrl, fetch, method: "POST", path, body: init.body }),
  };
}

export function metadataFromResponse(response) {
  const compatibilityDecision = response.headers.get("X-Zapna-Compatibility-Decision");
  return {
    status: response.status,
    block_kind: blockKindForStatus(response.status, compatibilityDecision),
    schema_version: response.headers.get("X-Zapna-Schema-Version"),
    route_status: response.headers.get("X-Zapna-Route-Status"),
    deprecation: response.headers.get("Deprecation"),
    sunset: response.headers.get("Sunset"),
    link: response.headers.get("Link"),
  };
}

export function blockKindForStatus(status, compatibilityDecision) {
  if (compatibilityDecision === "kill_switch_blocked") return "kill_switch";
  if (compatibilityDecision === "force_upgrade") return "force_upgrade";
  if (status === 410) return "route_sunset";
  if (status === 426) return "force_upgrade";
  if (status === 503) return "kill_switch";
  return "none";
}

export function createOldGeneratedClientFixtureRunner() {
  return {
    async executeFixture(fixture) {
      const client = createZapnaApiClient({
        baseUrl: "https://api.zapna.invalid",
        fetch: (request) => fixtureResponse(request, fixture),
      });
      switch (fixture.kind) {
        case "unknown_optional_response_fields": {
          const result = await client.GET("/v1/_meta/version-policy");
          return {
            decision: result.data.data.decision,
            reason: result.data.data.reason,
            schema_version: result.data.meta.schema_version,
          };
        }
        case "new_optional_request_defaults": {
          const result = await client.POST("/v1/admin/api-versioning/mobile-policies", { body: fixture.old_client_request_body });
          return {
            update_channel: result.data.update_channel,
          };
        }
        case "deprecated_route_headers": {
          const result = await client.GET("/v1/_meta/routes");
          return {
            route_status: result.metadata.route_status,
          };
        }
        case "sunset_route_problems": {
          const result = await client.GET("/v1/retired/resource");
          return {
            status: result.response.status,
            successor: result.error.meta.successor,
            migration_doc: result.error.meta.migration_doc,
          };
        }
        case "blocked_client_problems": {
          const result = await client.GET("/v1/customer/profile");
          return {
            status: result.response.status,
            support_route: result.error.meta.support_route,
          };
        }
        default:
          throw new Error(`unsupported old-client fixture kind ${fixture.kind}`);
      }
    },
  };
}

async function request({ baseUrl, fetch, method, path, body }) {
  const request = new Request(new URL(path, baseUrl), {
    method,
    body: body === undefined ? undefined : JSON.stringify(body),
    headers: body === undefined ? undefined : { "Content-Type": "application/json" },
  });
  const response = await fetch(request);
  const payload = await response.json();
  const result = { response, metadata: metadataFromResponse(response) };
  if (response.status >= 400) {
    result.error = payload;
  } else {
    result.data = payload;
  }
  return result;
}

async function fixtureResponse(request, fixture) {
  switch (fixture.kind) {
    case "unknown_optional_response_fields":
      return jsonResponse(fixture.current_response, 200, { "X-Zapna-Schema-Version": fixture.current_response.meta.schema_version });
    case "new_optional_request_defaults": {
      const requestBody = await request.json();
      if (Object.hasOwn(requestBody, "update_channel")) {
        throw new Error("old generated client sent new optional update_channel field");
      }
      return jsonResponse(fixture.server_defaulted_body);
    }
    case "deprecated_route_headers":
      return jsonResponse({}, 200, fixture.headers);
    case "sunset_route_problems":
      return jsonResponse({ code: "api.route_sunset", meta: fixture.problem.meta }, fixture.status);
    case "blocked_client_problems":
      return jsonResponse(
        { code: "mobile.force_upgrade_required", meta: { support_route: fixture.support_route } },
        fixture.status,
        { "X-Zapna-Compatibility-Decision": fixture.status === 503 ? "kill_switch_blocked" : "force_upgrade" },
      );
    default:
      throw new Error(`unsupported old-client fixture kind ${fixture.kind}`);
  }
}

function jsonResponse(body, status = 200, headers = {}) {
  return new Response(JSON.stringify(body), {
    status,
    headers: { "Content-Type": "application/json", ...headers },
  });
}
