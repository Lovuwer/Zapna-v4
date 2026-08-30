export type SourceColumnBinding =
  | Readonly<{ ok: true; profileColumnIndexes: readonly number[] }>
  | Readonly<{ ok: false }>;

export function bindCurrentSourceColumns(
  savedHeaders: readonly string[],
  relevantSavedHeaders: readonly string[],
  currentSourceColumns: readonly string[],
): SourceColumnBinding {
  const currentByNormalizedHeader = new Map<string, number>();
  for (const [index, sourceHeader] of currentSourceColumns.entries()) {
    const normalized = sourceHeaderIdentity(sourceHeader);
    if (!normalized || currentByNormalizedHeader.has(normalized)) return { ok: false };
    currentByNormalizedHeader.set(normalized, index);
  }

  for (const sourceHeader of relevantSavedHeaders) {
    if (!currentByNormalizedHeader.has(sourceHeaderIdentity(sourceHeader))) return { ok: false };
  }

  return {
    ok: true,
    profileColumnIndexes: savedHeaders.map((sourceHeader) =>
      currentByNormalizedHeader.get(sourceHeaderIdentity(sourceHeader)) ?? -1),
  };
}

export function sameSourceColumns(left: readonly string[], right: readonly string[]): boolean {
  return left.length === right.length && left.every(
    (sourceHeader, index) => sourceHeaderIdentity(sourceHeader) === sourceHeaderIdentity(right[index] ?? ""),
  );
}

export function inferredSourceHeaderRowNumber(
  rows: readonly Readonly<{ rowNumber: number }>[],
): number | null {
  if (rows.length === 0) return null;
  const firstDataRowNumber = Math.min(...rows.map((row) => row.rowNumber));
  if (!Number.isSafeInteger(firstDataRowNumber) || firstDataRowNumber <= 1) return null;
  return firstDataRowNumber - 1;
}

export function sourceHeaderIdentity(sourceHeader: string): string {
  const exact = sourceHeader.normalize("NFKC").trim().toLocaleLowerCase("en-US");
  if (!exact) return "";
  const semantic = exact.replace(/[^\p{L}\p{N}\p{M}]+/gu, "");
  return semantic || `symbol:${exact}`;
}


type DriftProfile = Readonly<{
  sourceShape: Readonly<{ headers: readonly string[] }>;
  sourceProductIdentity: Readonly<{ sourceHeader: string }>;
  mappings: readonly Readonly<{
    sourceHeader: string;
    targetField: string | null;
    ignored: boolean;
  }>[];
}>;

type DriftRow = Readonly<{ values: readonly string[] }>;

export function hasStrongCommerceTypeDrift(
  profile: DriftProfile,
  rows: readonly DriftRow[],
): boolean {
  const targetFields = new Set(["mrp_paise", "selling_price_paise", "stock_quantity"]);
  for (const mapping of profile.mappings) {
    if (mapping.ignored || mapping.targetField === null || !targetFields.has(mapping.targetField)) continue;
    const index = profile.sourceShape.headers.indexOf(mapping.sourceHeader);
    if (index < 0) return true;

    const populated = rows
      .map((row) => row.values[index]?.trim() ?? "")
      .filter((value) => value.length > 0);
    if (populated.length < 3) continue;

    const numericCount = populated.filter((value) => /^[+-]?\d+(?:\.\d+)?$/.test(value)).length;
    const nonNumericCount = populated.length - numericCount;
    if (nonNumericCount >= 3 && nonNumericCount * 4 >= populated.length * 3) return true;
  }
  return false;
}

export function hasStrongIdentityDrift(
  profile: DriftProfile,
  rows: readonly DriftRow[],
): boolean {
  if (rows.length < 4) return false;
  const identityIndex = profile.sourceShape.headers.indexOf(profile.sourceProductIdentity.sourceHeader);
  if (identityIndex < 0) return true;

  const identities = rows
    .map((row) => row.values[identityIndex]?.trim() ?? "")
    .filter((identity) => identity.length > 0);
  if (identities.length * 4 <= rows.length) return true;
  if (identities.length < 4) return false;

  const uniqueCount = new Set(identities).size;
  return uniqueCount * 2 <= identities.length;
}
