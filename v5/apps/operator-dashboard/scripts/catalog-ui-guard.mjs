import { readFile } from "node:fs/promises";

// The production catalog subset of prototype/ui-primitives.json. Keep business
// state in the existing import modules and shared interactions at one UI seam.
const files = [
  "src/imports/import-control-room-view.tsx",
  "src/imports/mapping-profile-review-panel.tsx",
  "src/imports/catalog-enrichment-panel.tsx",
  "src/imports/catalog-publication-panel.tsx",
];
const rules = [
  [/<select\b/, "Use AnimatedSelect for catalog dropdowns"],
  [/type=["']file["']/, "Use FileUpload for file selection"],
  [/className=["']setup-progress-rail["']/, "Use SetupProgressRail for setup progress"],
  [/className=["']customer-preview-frame["']/, "Use PreviewFrame for device chrome"],
  [/className=["']control-room["']/, "Render first catalog setup through CatalogSetupShell, not the legacy control-room shell"],
  [/className=["']workspace["']/, "Render first catalog setup through CatalogSetupShell, not the legacy workspace shell"],
  [/from ["'].*prototype\//, "Never import prototype state into production"],
];
const violations = [];
for (const file of files) {
  const source = await readFile(new URL(`../${file}`, import.meta.url), "utf8");
  for (const [pattern, message] of rules) {
    if (pattern.test(source)) violations.push(`${file}: ${message}`);
  }
}
if (violations.length) throw new Error(violations.join("\n"));
console.log("Production catalog UI primitive guard passed.");
