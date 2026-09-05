import type { SourceSkuPreviewBackend } from "@zapna/v5-api";

export type DetectedGolden40Table = Readonly<{
  sourceType: "xlsx";
  sheetName: string;
  headerRowNumber: number;
  headers: readonly string[];
  rows: readonly (readonly string[])[];
}>;

export function detectGolden40Table(fixtureUrl: URL): Promise<DetectedGolden40Table>;

export function detectedGolden40Backend(input: Readonly<{
  table: DetectedGolden40Table;
  parseRunId: string;
  parseRunVersion: number;
  scope: Readonly<{ storeId: string; outletId: string }>;
  createdAt?: string;
}>): SourceSkuPreviewBackend;

export function detectedGolden40SnapshotsBackend(input: Readonly<{
  scope: Readonly<{ storeId: string; outletId: string }>;
  snapshots: ReadonlyMap<string, Readonly<{
    table: DetectedGolden40Table;
    parseRunVersion: number;
    createdAt?: string;
  }>>;
}>): SourceSkuPreviewBackend;
