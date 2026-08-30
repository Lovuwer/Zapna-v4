import { handleMappingProfileGateway } from "../../../../../../../../../../../imports/mapping-profile-gateway";

export const runtime = "nodejs";

export async function POST(request: Request): Promise<Response> {
  return handleMappingProfileGateway(request);
}
