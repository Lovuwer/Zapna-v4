import { bootstrapPickerAppRuntime, registerPickerLoginCompletionPolicyCheck } from "../src/api-client.js";

registerPickerLoginCompletionPolicyCheck();
void bootstrapPickerAppRuntime();

export default function PickerAppRoot() {
  return null;
}
