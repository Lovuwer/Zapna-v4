import { readdir, readFile } from "node:fs/promises";
import { extname, join, relative } from "node:path";
import { fileURLToPath } from "node:url";

const root = fileURLToPath(new URL("..", import.meta.url));
const scanRoots = [root];
const canonicalPrimitive = join(root, "components", "ui.tsx");
const canonicalSetupShell = join(root, "app", "page.tsx");
const violations = [];
const ignoredDirectories = new Set(["node_modules", ".next", "public", "scripts"]);

async function walk(directory) {
  const entries = await readdir(directory, { withFileTypes: true });
  for (const entry of entries) {
    const path = join(directory, entry.name);
    if (entry.isDirectory()) {
      if (ignoredDirectories.has(entry.name)) continue;
      await walk(path);
      continue;
    }
    if (![".tsx", ".ts"].includes(extname(path)) || path === canonicalPrimitive) continue;
    const source = await readFile(path, "utf8");
    const checks = [
      [/<select\b/i, "raw <select>; use AnimatedSelect"],
      [/type\s*=\s*["']time["']/i, 'raw input[type="time"]; use TimeSelect'],
      [/type\s*=\s*["']range["']/i, 'raw input[type="range"]; use MotionSlider'],
      [/type\s*=\s*["']file["']/i, 'raw input[type="file"]; use FileUpload'],
      [/type\s*=\s*["']checkbox["']/i, 'raw input[type="checkbox"]; use CheckboxField or ToggleSwitch'],
      [/type\s*=\s*["']radio["']/i, 'raw input[type="radio"]; use ChoiceCard'],
      [/role\s*=\s*["'](?:combobox|listbox)["']/i, "hand-authored combobox/listbox; extend AnimatedSelect"],
      [/@base-ui\/react(?:\/|["'])/i, "direct Base UI import; extend the canonical primitive in components/ui.tsx"],
      [/from\s+["']lucide-react["']/i, "direct Lucide import; extend the canonical Icon mapping in components/ui.tsx"],
      [/role\s*=\s*["']tablist["']/i, "hand-authored tablist; use AnimatedTabs"],
      [/className\s*=\s*["'][^"']*\bbutton\s+(?:primary|secondary)\b/i, "raw primary/secondary action; use Button"],
      [/<(?:details|summary)\b/i, "raw disclosure; use Disclosure"],
      [/aria-label\s*=\s*["']Setup progress["']/i, "hand-authored setup progress; use SetupProgressRail"],
      [/className\s*=\s*["'][^"']*\bstepper\b/i, "legacy setup stepper; use SetupProgressRail"],
      [/className\s*=\s*["'][^"']*\bpreview-(?:desktop|mobile)\b/i, "legacy customer preview wrapper; use PreviewFrame"],
      [/className\s*=\s*["'][^"']*\bpreview-(?:phone|browser)-chrome\b/i, "hand-authored customer preview frame; use PreviewFrame"],
      [/role\s*=\s*["']switch["']/i, "hand-authored switch; use ToggleSwitch"],
      [/className\s*=\s*["'][^"']*\boption-card\b/i, "legacy checkbox card; use ChoiceCard or ToggleSwitch"],
      [/className\s*=\s*["'][^"']*\bconditional-reveal\b/i, "hand-authored conditional reveal; use ConditionalReveal"],
      [/className\s*=\s*["'][^"']*\bhelp-tooltip-(?:trigger|popup)\b/i, "hand-authored contextual tooltip; use HelpTooltip"],
      [/className\s*=\s*["'][^"']*\bonboarding-step\b/i, "hand-authored onboarding page transition; use SetupStepTransition"],
    ];
    for (const [pattern, message] of checks) {
      if (pattern.test(source)) {
        violations.push(`${relative(root, path)}: ${message}`);
      }
    }
    for (const match of source.matchAll(/className\s*=\s*["']([^"']+)["']/gi)) {
      const classes = match[1].split(/\s+/);
      if (classes.includes("tabs")) {
        violations.push(`${relative(root, path)}: hand-authored tabs; use AnimatedTabs`);
        break;
      }
      if (classes.includes("choice-card")) {
        violations.push(`${relative(root, path)}: hand-authored choice card; use ChoiceCard`);
        break;
      }
    }
    if (
      path !== canonicalSetupShell &&
      /\b(?:onboarding-main|viewport-fit-shell)\b/i.test(source)
    ) {
      violations.push(
        `${relative(root, path)}: alternate onboarding shell; deepen ViewportFitShell in app/page.tsx + app/style.css`,
      );
    }
  }
}

for (const directory of scanRoots) await walk(directory);

const setupShellSource = await readFile(canonicalSetupShell, "utf8");
if (!setupShellSource.includes("viewport-fit-shell")) {
  violations.push("app/page.tsx: ViewportFitShell ownership marker is missing");
}

if (violations.length) {
  console.error("Zapna UI primitive guard failed:\n" + violations.map((v) => `- ${v}`).join("\n"));
  process.exit(1);
}

console.log("Zapna UI primitive guard passed.");
