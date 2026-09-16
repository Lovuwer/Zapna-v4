// Test-only access to private ImportModule evidence scanning. This file is not
// exported by @zapna/v5-api; production application composition sees only the
// bounded ImportModule contract from app.ts.
export {
  createMemoryImportModuleForTest,
  createPostgresImportModuleForTest,
} from "./import-snapshot.js";
