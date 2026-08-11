import { useLocalSearchParams } from 'expo-router';

import { PlaceSearchScreen } from '../../src/features/address/PlaceSearchScreen';

export default function PlaceSearchRoute() {
  const { mode, from } = useLocalSearchParams<{
    mode?: 'new' | 'confirm';
    from?: string;
  }>();

  return <PlaceSearchScreen mode={mode} from={from} />;
}
