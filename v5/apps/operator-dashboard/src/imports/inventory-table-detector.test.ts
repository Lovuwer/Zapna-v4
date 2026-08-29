import { describe, expect, it } from "vitest";
import { detectInventoryTable } from "./inventory-table-detector";

describe("inventory table XLSX safety", () => {
  it("rejects an XLSX entry whose declared expansion is unsafe before decompression", async () => {
    const file = new File([declaredZipEntry("xl/workbook.xml", 1, 33 * 1024 * 1024)], "bomb.xlsx", {
      type: "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
    });
    await expect(detectInventoryTable(file)).rejects.toThrow(/unsafe xlsx zip/i);
  });

  it("rejects a highly compressed declared entry before decompression", async () => {
    const file = new File([declaredZipEntry("xl/workbook.xml", 100, 3000)], "ratio.xlsx", {
      type: "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
    });
    await expect(detectInventoryTable(file)).rejects.toThrow(/unsafe xlsx zip/i);
  });
});

function declaredZipEntry(name: string, compressedSize: number, uncompressedSize: number): Uint8Array {
  const encoded = new TextEncoder().encode(name);
  const centralSize = 46 + encoded.length;
  const bytes = new Uint8Array(centralSize + 22);
  const view = new DataView(bytes.buffer);
  view.setUint32(0, 0x02014b50, true);
  view.setUint16(10, 8, true);
  view.setUint32(20, compressedSize, true);
  view.setUint32(24, uncompressedSize, true);
  view.setUint16(28, encoded.length, true);
  bytes.set(encoded, 46);
  const end = centralSize;
  view.setUint32(end, 0x06054b50, true);
  view.setUint16(end + 8, 1, true);
  view.setUint16(end + 10, 1, true);
  view.setUint32(end + 12, centralSize, true);
  view.setUint32(end + 16, 0, true);
  return bytes;
}
