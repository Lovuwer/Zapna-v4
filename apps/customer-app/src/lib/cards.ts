// src/lib/cards.ts
// Demo card capture: format-as-you-type helpers + validation. Nothing is stored
// beyond the session; the last4 only labels the chosen pay method.

/** "4111111111111111" → "4111 1111 1111 1111" (16 digits max). */
export function formatCardNumber(raw: string): string {
  const digits = raw.replace(/\D/g, '').slice(0, 16);
  return digits.replace(/(.{4})/g, '$1 ').trim();
}

/** Standard Luhn checksum over a digit string. */
export function luhnValid(digits: string): boolean {
  let sum = 0;
  for (let i = 0; i < digits.length; i++) {
    let d = digits.charCodeAt(digits.length - 1 - i) - 48;
    if (i % 2 === 1) {
      d *= 2;
      if (d > 9) d -= 9;
    }
    sum += d;
  }
  return digits.length > 0 && sum % 10 === 0;
}

export function isValidCardNumber(formatted: string): boolean {
  const digits = formatted.replace(/\s/g, '');
  return /^\d{16}$/.test(digits) && luhnValid(digits);
}

/** "1230" → "12/30"; typing stays digit-only with the slash auto-inserted. */
export function formatExpiry(raw: string): string {
  const digits = raw.replace(/\D/g, '').slice(0, 4);
  return digits.length > 2 ? `${digits.slice(0, 2)}/${digits.slice(2)}` : digits;
}

/** MM/YY, real month, not in the past (valid through the end of its month). */
export function isValidExpiry(value: string, now: Date = new Date()): boolean {
  const m = /^(\d{2})\/(\d{2})$/.exec(value);
  if (!m) return false;
  const month = parseInt(m[1], 10);
  const year = 2000 + parseInt(m[2], 10);
  if (month < 1 || month > 12) return false;
  // First day of the month AFTER expiry — the card works until then.
  return new Date(year, month, 1) > now;
}

export function isValidCvv(value: string): boolean {
  return /^\d{3,4}$/.test(value);
}

export function cardLast4(formatted: string): string {
  return formatted.replace(/\D/g, '').slice(-4);
}
