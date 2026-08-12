import { OperatorSettingsRoute } from "../../../settings/operator-settings-route";

export default function SettingsPage() {
  return <OperatorSettingsRoute runtimeInput={{
    apiOrigin: process.env.ZAPNA_OPERATOR_API_ORIGIN,
    authMode: process.env.ZAPNA_OPERATOR_AUTH_MODE,
    production: process.env.NODE_ENV === "production"
  }} />;
}
