import { describe, expect, it } from "vitest";
import { deflateRawSync } from "node:zlib";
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

  it("stops forged XLSX expansion when actual output exceeds the validated declaration", async () => {
    const actual = new TextEncoder().encode("A".repeat(256 * 1024));
    const file = new File([compressedZipEntry("xl/workbook.xml", actual, 2048)], "forged-size.xlsx", {
      type: "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
    });
    await expect(detectInventoryTable(file)).rejects.toThrow(/expanded size/i);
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

function compressedZipEntry(name: string, actual: Uint8Array, declaredUncompressedSize: number): Uint8Array {
  const encoded = new TextEncoder().encode(name);
  const compressed = deflateRawSync(actual);
  const localSize = 30 + encoded.length + compressed.byteLength;
  const centralSize = 46 + encoded.length;
  const bytes = new Uint8Array(localSize + centralSize + 22);
  const view = new DataView(bytes.buffer);

  view.setUint32(0, 0x04034b50, true);
  view.setUint16(8, 8, true);
  view.setUint32(18, compressed.byteLength, true);
  view.setUint32(22, declaredUncompressedSize, true);
  view.setUint16(26, encoded.length, true);
  bytes.set(encoded, 30);
  bytes.set(compressed, 30 + encoded.length);

  const centralOffset = localSize;
  view.setUint32(centralOffset, 0x02014b50, true);
  view.setUint16(centralOffset + 10, 8, true);
  view.setUint32(centralOffset + 20, compressed.byteLength, true);
  view.setUint32(centralOffset + 24, declaredUncompressedSize, true);
  view.setUint16(centralOffset + 28, encoded.length, true);
  view.setUint32(centralOffset + 42, 0, true);
  bytes.set(encoded, centralOffset + 46);

  const end = centralOffset + centralSize;
  view.setUint32(end, 0x06054b50, true);
  view.setUint16(end + 8, 1, true);
  view.setUint16(end + 10, 1, true);
  view.setUint32(end + 12, centralSize, true);
  view.setUint32(end + 16, centralOffset, true);
  return bytes;
}
