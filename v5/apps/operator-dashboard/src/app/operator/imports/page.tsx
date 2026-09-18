import { ImportSnapshotRoute } from "../../../imports/import-snapshot-route";

export const dynamic = "force-dynamic";

export default function ImportsPage() {
  return <ImportSnapshotRoute runtimeInput={{
    apiOrigin: process.env.ZAPNA_OPERATOR_API_ORIGIN,
    production: process.env.NODE_ENV === "production",
  }} />;
}
