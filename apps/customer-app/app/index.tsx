import { bootstrapCustomerAppRuntime, registerCustomerLoginCompletionPolicyCheck } from "../src/api-client.js";

registerCustomerLoginCompletionPolicyCheck();
void bootstrapCustomerAppRuntime();

export default function CustomerAppRoot() {
  return null;
}
