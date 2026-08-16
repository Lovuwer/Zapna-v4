import { OperatorCatalogImageRoute } from "../../../catalog/operator-catalog-image-route";

export default function CatalogPage() {
  return <OperatorCatalogImageRoute runtimeInput={{
    apiOrigin: process.env.ZAPNA_OPERATOR_API_ORIGIN,
    authMode: process.env.ZAPNA_OPERATOR_AUTH_MODE,
    uploadStorageOrigins: process.env.ZAPNA_OPERATOR_UPLOAD_STORAGE_ORIGINS,
    production: process.env.NODE_ENV === "production"
  }} />;
}
