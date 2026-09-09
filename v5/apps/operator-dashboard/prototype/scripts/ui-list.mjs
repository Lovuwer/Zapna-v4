import { readFile } from "node:fs/promises";
import { fileURLToPath } from "node:url";

const registryPath = fileURLToPath(new URL("../ui-primitives.json", import.meta.url));
const registry = JSON.parse(await readFile(registryPath, "utf8"));

console.log("Zapna prototype UI primitives:\n");
for (const primitive of registry) {
  console.log(`${primitive.name.padEnd(20)} ${primitive.useFor}`);
}
console.log("\nReuse or deepen one of these before creating a new interactive primitive.");
