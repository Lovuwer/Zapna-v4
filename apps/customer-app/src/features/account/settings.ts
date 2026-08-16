export const RECOMMENDATION_CHANNELS = [
  { key: 'whatsapp', label: 'WhatsApp' },
  { key: 'email', label: 'Email' },
  { key: 'sms', label: 'SMS' },
  { key: 'push', label: 'Push notifications' },
] as const;

export type RecommendationChannel = (typeof RECOMMENDATION_CHANNELS)[number]['key'];

export const DEFAULT_RECOMMENDATION_CHANNELS = Object.fromEntries(
  RECOMMENDATION_CHANNELS.map(({ key }) => [key, true])
) as Record<RecommendationChannel, boolean>;
