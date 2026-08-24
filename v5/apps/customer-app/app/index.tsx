import { Redirect } from 'expo-router';

import { useOnboarding } from '../src/store/onboarding';

export default function CustomerEntryRoute() {
  const hydrated = useOnboarding((state) => state._hydrated);
  const hasOnboarded = useOnboarding((state) => state.hasOnboarded);
  const signedIn = useOnboarding((state) => state.signedIn);

  if (!hydrated) return null;
  if (hasOnboarded) return <Redirect href="/(tabs)" />;
  return (
    <Redirect
      href={signedIn ? '/onboarding/location' : '/onboarding/login'}
    />
  );
}
