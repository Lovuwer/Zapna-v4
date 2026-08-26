import assert from "node:assert/strict";
import { mkdtemp, readFile, rm, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join } from "node:path";
import test from "node:test";
import { gzipSync } from "node:zlib";
import {
  openOpenFoodFactsReferenceIndex,
  prepareOpenFoodFactsReferenceIndex,
} from "./open-food-facts-reference.js";

test("a prepared Open Food Facts export is queryable by normalized trustworthy GTIN", async () => {
  const directory = await mkdtemp(join(tmpdir(), "zapna-off-reference-"));
  const sourcePath = join(directory, "open-food-facts-products.csv.gz");
  const indexPath = join(directory, "open-food-facts.sqlite");

  try {
    const fixture = await readFile(new URL("./fixtures/open-food-facts-products.csv", import.meta.url));
    await writeFile(sourcePath, gzipSync(fixture));
    const result = await prepareOpenFoodFactsReferenceIndex({
      sourcePath,
      indexPath,
    });
    assert.deepEqual(result, { importedCount: 2, skippedCount: 7 });
    await rm(sourcePath);

    const reference = openOpenFoodFactsReferenceIndex(indexPath);
    try {
      assert.deepEqual(reference.lookupByGtin("03017624010701"), {
        gtin: "03017624010701",
        name: "Nutella",
        brand: "Ferrero",
        quantity: "350 g",
        productUrl: "https://world.openfoodfacts.org/product/3017624010701",
        image: {
          url: "https://images.openfoodfacts.org/images/products/301/762/401/0701/front_en.123.400.jpg",
          source: "Open Food Facts",
          license: "CC-BY-SA-3.0",
        },
        provenance: {
          source: "Open Food Facts",
          sourceRecordId: "3017624010701",
          dataLicense: "ODbL-1.0",
          attribution: "Open Food Facts contributors",
        },
      });
      assert.equal(reference.lookupByGtin("not-a-gtin"), undefined);
      assert.equal(reference.lookupByGtin("00000017"), undefined);
      assert.equal(reference.lookupByGtin("20000004"), undefined);
    } finally {
      reference.close();
    }
  } finally {
    await rm(directory, { recursive: true, force: true });
  }
});

test("preparing the same local index again replaces stale OFF reference candidates", async () => {
  const directory = await mkdtemp(join(tmpdir(), "zapna-off-reference-repeat-"));
  const sourcePath = join(directory, "open-food-facts-products.csv");
  const indexPath = join(directory, "open-food-facts.sqlite");

  try {
    const fixture = await readFile(new URL("./fixtures/open-food-facts-products.csv", import.meta.url));
    await writeFile(sourcePath, fixture);
    await prepareOpenFoodFactsReferenceIndex({ sourcePath, indexPath });

    await writeFile(
      sourcePath,
      [
        "code\turl\tproduct_name\tbrands\tquantity\timage_front_url",
        "8901030895487\thttps://world.openfoodfacts.org/product/8901030895487\tRed Label Tea\tBrooke Bond\t500 g\t",
        "",
      ].join("\n"),
    );
    assert.deepEqual(
      await prepareOpenFoodFactsReferenceIndex({ sourcePath, indexPath }),
      { importedCount: 1, skippedCount: 0 },
    );

    const reference = openOpenFoodFactsReferenceIndex(indexPath);
    try {
      assert.equal(reference.lookupByGtin("3017624010701"), undefined);
      assert.equal(reference.lookupByGtin("8901030895487")?.name, "Red Label Tea");
    } finally {
      reference.close();
    }
  } finally {
    await rm(directory, { recursive: true, force: true });
  }
});
