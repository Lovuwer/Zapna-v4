export const GOLDEN_STAGES = Object.freeze([
  stage("candidate-runtime", "Deployment and runtime identity"),
  stage("owner-bootstrap", "Owner bootstrap"),
  stage("store-outlet-configuration", "Store and outlet configuration"),
  stage("staff-provisioning", "Picker and rider provisioning"),
  stage("workbook-upload-scan", "Workbook upload and clean scan"),
  stage("catalog-parse-map", "Catalog parse and mapping"),
  stage("catalog-review-publish", "Catalog review and publication"),
  stage("image-catalog-visibility", "Images and customer visibility"),
  stage("customer-session", "Customer session", true),
  stage("customer-address", "Customer address and serviceability", true),
  stage("customer-browse-cart", "Customer browse and cart", true),
  stage("cod-order-admission", "COD order admission", true),
  stage("operator-order-observation", "Operator order observation"),
  stage("picker-fulfilment", "Picker fulfilment", true),
  stage("rider-delivery", "Rider delivery", true),
  stage("customer-final-status", "Customer delivered status and stock readback", true),
]);

export const GOLDEN_STAGE_IDS = Object.freeze(GOLDEN_STAGES.map(({ id }) => id));

export function stageIndex(stageId) {
  const index = GOLDEN_STAGE_IDS.indexOf(stageId);
  if (index === -1) throw new Error(`unknown golden stage: ${stageId}`);
  return index;
}

export function stageDefinition(stageId) {
  return GOLDEN_STAGES[stageIndex(stageId)];
}

function stage(id, label, androidRequired = false) {
  return Object.freeze({ id, label, androidRequired });
}
