import { describe, expect, it } from "vitest";
import { createMappingProfileGateway } from "./mapping-profile-gateway";

describe("mapping profile gateway", () => {
  it("forwards the same mapping path and payload to the standalone V5 API", async () => {
    let seen: Request | undefined;
    const gateway = createMappingProfileGateway({
      apiOrigin: "https://v5-api.example.test",
      fetch: async (request) => {
        seen = request;
        return new Response(JSON.stringify({ proposalId: "proposal-1" }), {
          status: 201,
          headers: { "content-type": "application/json" },
        });
      },
    });

    const body = JSON.stringify({
      aiSampleDisclosureAcknowledged: true,
      sheetName: "Stock",
      headerRowNumber: 1,
      headers: ["ITEMCODE", "ITEMNAME"],
      rows: [["100482", "Coca-Cola 750ml"]],
    });
    const response = await gateway(new Request(
      "https://operator.example.test/api/v1/stores/store-1/outlets/outlet-1/operator/mapping-profile-proposals",
      {
        method: "POST",
        headers: { "content-type": "application/json" },
        body,
      },
    ));

    expect(response.status).toBe(201);
    expect(await response.json()).toEqual({ proposalId: "proposal-1" });
    expect(seen?.url).toBe(
      "https://v5-api.example.test/api/v1/stores/store-1/outlets/outlet-1/operator/mapping-profile-proposals",
    );
    expect(await seen!.text()).toBe(body);
  });

  it("does not keep owner-session state in the Operator process", async () => {
    const paths: string[] = [];
    const upstream = async (request: Request) => {
      paths.push(new URL(request.url).pathname + new URL(request.url).search);
      return Response.json({ parseRunId: "parse-7", parseRunVersion: 7 });
    };
    const first = createMappingProfileGateway({
      apiOrigin: "https://v5-api.example.test",
      fetch: upstream,
    });
    const second = createMappingProfileGateway({
      apiOrigin: "https://v5-api.example.test",
      fetch: upstream,
    });
    const url = "https://operator.example.test/api/v1/stores/store-1/outlets/outlet-1/operator/owner-import-session?parseRunId=parse-7&parseRunVersion=7";

    expect((await first(new Request(url))).status).toBe(200);
    expect((await second(new Request(url))).status).toBe(200);
    expect(paths).toEqual([
      "/api/v1/stores/store-1/outlets/outlet-1/operator/owner-import-session?parseRunId=parse-7&parseRunVersion=7",
      "/api/v1/stores/store-1/outlets/outlet-1/operator/owner-import-session?parseRunId=parse-7&parseRunVersion=7",
    ]);
  });
});
