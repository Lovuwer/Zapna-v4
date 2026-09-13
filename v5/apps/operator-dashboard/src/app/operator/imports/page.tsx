import { ImportControlRoomRoute } from "../../../imports/import-control-room-route";

export const dynamic = "force-dynamic";

export default function ImportsPage() {
  return <ImportControlRoomRoute runtimeInput={{ apiOrigin: process.env.ZAPNA_OPERATOR_API_ORIGIN, authMode: process.env.ZAPNA_OPERATOR_AUTH_MODE, uploadStorageOrigins: process.env.ZAPNA_OPERATOR_UPLOAD_STORAGE_ORIGINS, production: process.env.NODE_ENV === "production" }} />;
}
