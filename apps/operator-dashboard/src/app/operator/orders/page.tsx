import { OperatorOrderBoardRoute } from "../../../orders/operator-order-board-route";

export default function OrdersPage() {
  return <OperatorOrderBoardRoute runtimeInput={{
    apiOrigin: process.env.ZAPNA_OPERATOR_API_ORIGIN,
    authMode: process.env.ZAPNA_OPERATOR_AUTH_MODE,
    production: process.env.NODE_ENV === "production"
  }} />;
}
