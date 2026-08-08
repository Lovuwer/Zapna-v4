import { headers } from "next/headers";
import { ImportControlRoomRoute } from "../../../imports/import-control-room-route";

export default async function ImportsPage() {
  const hostMode = process.env.ZAPNA_OPERATOR_HOST_MODE === "1";
  const requestHeaders = hostMode ? await headers() : undefined;
  const runtimeInput = hostMode
    ? {
        apiOrigin: requestHeaders?.get("x-zapna-operator-host-api-origin"),
        authMode: requestHeaders?.get("x-zapna-operator-host-auth-mode"),
        uploadStorageOrigins: requestHeaders?.get("x-zapna-operator-host-upload-origin"),
        production: false,
        storeId: requestHeaders?.get("x-zapna-operator-host-store-id"),
        outletId: requestHeaders?.get("x-zapna-operator-host-outlet-id")
      }
    : {
        apiOrigin: process.env.ZAPNA_OPERATOR_API_ORIGIN,
        authMode: process.env.ZAPNA_OPERATOR_AUTH_MODE,
        uploadStorageOrigins: process.env.ZAPNA_OPERATOR_UPLOAD_STORAGE_ORIGINS,
        production: process.env.NODE_ENV === "production",
        storeId: process.env.ZAPNA_OPERATOR_STORE_ID,
        outletId: process.env.ZAPNA_OPERATOR_OUTLET_ID
      };
  return <ImportControlRoomRoute runtimeInput={runtimeInput} />;
}
