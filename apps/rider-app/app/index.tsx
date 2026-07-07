import { bootstrapRiderAppRuntime, registerRiderLoginCompletionPolicyCheck } from "../src/api-client.js";

registerRiderLoginCompletionPolicyCheck();
void bootstrapRiderAppRuntime();

export default function RiderAppRoot() {
  return null;
}
