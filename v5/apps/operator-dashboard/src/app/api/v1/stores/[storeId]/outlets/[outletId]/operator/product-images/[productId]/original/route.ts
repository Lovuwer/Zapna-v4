import { handleMappingProfileGateway } from "../../../../../../../../../../../imports/mapping-profile-gateway";

export const runtime = "nodejs";

export async function GET(request: Request): Promise<Response> {
  return handleMappingProfileGateway(request);
}
