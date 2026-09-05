import { JSDOM } from "jsdom";
import { detectInventoryTable } from "../../operator-dashboard/src/imports/inventory-table-detector.ts";
import { createGolden40TableDetector } from "../../operator-dashboard/src/imports/golden40-table-detector.test-support.mjs";
export { detectedGolden40SnapshotsBackend } from "../../operator-dashboard/src/imports/golden40-staged-backend.test-support.mjs";

export const detectGolden40Table = createGolden40TableDetector({ JSDOM, detectInventoryTable });
