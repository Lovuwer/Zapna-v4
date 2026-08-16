import { normalisePhoneDigits } from '../../components/onboarding/login/authInput';

export type ProfileFieldName = 'name' | 'email' | 'mobile';

export interface ProfileChangeConfirmation {
  title: string;
  message: string;
}

const MOBILE_PATTERN = /^\d{10}$/;
const EMAIL_PATTERN = /[a-zA-Z0-9.!#$%&'*+/=?^_`{|}~-]+(@)[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?(?:\.[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?)+(?![-_])/;

export const normaliseMobileNumber = normalisePhoneDigits;

export function isProfileValueValid(field: ProfileFieldName, value: string): boolean {
  if (field === 'name') return value.trim().length > 0;
  if (field === 'mobile') return MOBILE_PATTERN.test(value);
  return EMAIL_PATTERN.test(value);
}

export function isProfileUpdateAllowed(
  field: ProfileFieldName,
  currentValue: string,
  draftValue: string
): boolean {
  const candidate = field === 'mobile' ? draftValue : draftValue.trim();
  return candidate !== currentValue && isProfileValueValid(field, candidate);
}

export function getProfileChangeConfirmation(
  field: ProfileFieldName,
  currentValue: string
): ProfileChangeConfirmation | undefined {
  if (field === 'email') {
    return {
      title: 'Are You Sure?',
      message: `You will not be able to reuse email ${currentValue} for the next 1 month. Do you want to continue?`,
    };
  }

  if (field === 'mobile') {
    return {
      title: 'Are You Sure?',
      message: `You will not be able to reuse number ${currentValue} for the next 6 months. Do you want to continue?`,
    };
  }

  return undefined;
}
