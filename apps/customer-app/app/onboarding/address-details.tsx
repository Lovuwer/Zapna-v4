import { useLocalSearchParams } from 'expo-router';

import { AddressDetailsScreen } from '../../src/features/address/AddressDetailsScreen';
import { addressLine } from '../../src/lib/addressBook';
import { useSelectedAddress } from '../../src/store/addresses';

function numberParam(value: string | undefined, fallback: number): number {
  const parsed = Number(value);
  return Number.isFinite(parsed) ? parsed : fallback;
}

export default function AddressDetailsRoute() {
  const selectedAddress = useSelectedAddress();
  const params = useLocalSearchParams<{
    placeName?: string;
    area?: string;
    fullAddress?: string;
    addressLine1?: string;
    addressLine2?: string;
    city?: string;
    state?: string;
    postalCode?: string;
    providerPlaceId?: string;
    lat?: string;
    lng?: string;
    mode?: 'new' | 'confirm';
    from?: string;
  }>();

  return (
    <AddressDetailsScreen
      placeName={
        params.placeName || selectedAddress?.saveAs || 'Selected Location'
      }
      area={
        params.area ||
        (selectedAddress ? addressLine(selectedAddress) : 'Kottayam, Kerala')
      }
      fullAddress={
        params.fullAddress ||
        (selectedAddress ? addressLine(selectedAddress) : params.area)
      }
      addressLine1={params.addressLine1}
      addressLine2={params.addressLine2}
      city={params.city}
      state={params.state}
      postalCode={params.postalCode}
      providerPlaceId={params.providerPlaceId}
      lat={numberParam(params.lat, selectedAddress?.lat ?? 9.5916)}
      lng={numberParam(params.lng, selectedAddress?.lng ?? 76.5222)}
      mode={params.mode}
      from={params.from}
    />
  );
}
