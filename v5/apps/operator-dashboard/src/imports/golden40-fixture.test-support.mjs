import { JSDOM } from "jsdom";
import { detectInventoryTable } from "./inventory-table-detector.ts";
import { createGolden40TableDetector } from "./golden40-table-detector.test-support.mjs";
export { detectedGolden40Backend, detectedGolden40SnapshotsBackend } from "./golden40-staged-backend.test-support.mjs";

export const detectGolden40Table = createGolden40TableDetector({ JSDOM, detectInventoryTable });
