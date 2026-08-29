export function normalizeTrustworthyGtin(value: string): string | undefined {
  const digits = value.trim();
  if (!/^(?:\d{8}|\d{12}|\d{13}|\d{14})$/.test(digits)) return undefined;
  if (/^0+$/.test(digits)) return undefined;
  if (isRestrictedCirculationGtin(digits)) return undefined;

  const payload = digits.slice(0, -1);
  const expectedCheckDigit = Number(digits.at(-1));
  let sum = 0;
  for (let index = payload.length - 1, weight = 3; index >= 0; index -= 1, weight = weight === 3 ? 1 : 3) {
    sum += Number(payload[index]) * weight;
  }
  const actualCheckDigit = (10 - (sum % 10)) % 10;
  if (actualCheckDigit !== expectedCheckDigit) return undefined;
  return digits.padStart(14, "0");
}

function isRestrictedCirculationGtin(digits: string): boolean {
  if (digits.length === 8) return /^[02]/.test(digits);
  if (digits.length === 12) return /^[24]/.test(digits);
  if (digits.length === 13) return /^(?:02|04|2)/.test(digits);
  if (digits.length === 14) {
    return digits.startsWith("9") || /^(?:02|04|2)/.test(digits.slice(1));
  }
  return false;
}
