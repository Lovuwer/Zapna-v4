const BASE_URL = "https://api.zapna.invalid";

export async function executeV2033OldClientResponseCase(clientModule, fixture) {
  const requests = [];
  const client = clientModule.createZapnaApiClient({
    baseUrl: BASE_URL,
    fetch: async (request) => {
      requests.push({
        method: request.method,
        path: new URL(request.url).pathname,
        body: await request.clone().text(),
      });
      return new Response(JSON.stringify(fixture.current_response), {
        status: fixture.response_status,
        headers: { "Content-Type": "application/json" },
      });
    },
  });

  let result;
  switch (fixture.operation_id) {
    case "createImportParseRun":
      result = await client.POST(fixture.path, { body: fixture.old_client_request_body });
      return {
        observation: {
          parse_run_id: result.data.data.parse_run_id,
          state: result.data.data.state,
          source_format: result.data.data.source_format,
        },
        requests,
      };
    case "getImportParseRun":
      result = await client.GET(fixture.path);
      return {
        observation: {
          parse_run_id: result.data.data.parse_run_id,
          state: result.data.data.state,
          row_count_staged: result.data.data.row_count_staged,
        },
        requests,
      };
    case "listImportParseRunRows":
      result = await client.GET(fixture.path);
      return {
        observation: {
          row_count: result.data.data.rows.length,
          next_cursor: result.data.data.page.next_cursor,
        },
        requests,
      };
    default:
      throw new Error(`unsupported V2-033 old-client operation ${fixture.operation_id}`);
  }
}
