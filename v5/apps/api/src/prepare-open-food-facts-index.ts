import { prepareOpenFoodFactsReferenceIndex } from "./open-food-facts-reference.js";

const [sourcePath, indexPath] = process.argv.slice(2);
if (!sourcePath || !indexPath) {
  console.error(
    "Usage: pnpm --filter @zapna/v5-api off:prepare <OFF .csv[.gz] export> <local index path>",
  );
  process.exitCode = 1;
} else {
  const result = await prepareOpenFoodFactsReferenceIndex({ sourcePath, indexPath });
  console.log(
    JSON.stringify({
      indexPath,
      importedCount: result.importedCount,
      skippedCount: result.skippedCount,
    }),
  );
}
