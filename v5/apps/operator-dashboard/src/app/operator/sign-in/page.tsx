import { OperatorSignIn } from "../../../auth/operator-sign-in";

export default function OperatorSignInPage() {
  return <OperatorSignIn runtimeInput={{
    authMode: process.env.ZAPNA_OPERATOR_AUTH_MODE,
    apiOrigin: process.env.ZAPNA_OPERATOR_API_ORIGIN,
    production: process.env.NODE_ENV === "production"
  }} />;
}
