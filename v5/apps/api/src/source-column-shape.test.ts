import assert from "node:assert/strict";
import test from "node:test";
import { bindCurrentSourceColumns, sameSourceColumns, sourceHeaderIdentity } from "./source-column-shape.js";

test("source-column binding preserves Unicode and symbol-only headers", () => {
  const devanagari = "\u0928\u093e\u092e";
  const rupee = "\u20b9";
  const saved = [devanagari, rupee, "Item Name"];
  const binding = bindCurrentSourceColumns(saved, saved, [devanagari, rupee, "Item Name"]);
  assert.deepEqual(binding, { ok: true, profileColumnIndexes: [0, 1, 2] });
  assert.equal(sameSourceColumns(saved, [devanagari, rupee, "Item Name"]), true);
  assert.notEqual(sourceHeaderIdentity(devanagari), sourceHeaderIdentity(rupee));
  assert.equal(sameSourceColumns(saved, [devanagari, "$", "Item Name"]), false);
});
