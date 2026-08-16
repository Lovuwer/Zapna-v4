import { ApiError } from './client';
import {
  NonServiceableReason,
  ServiceabilityStatus,
  ServiceabilityType,
  type ServiceabilityDetails,
} from './serviceability';
import { useAddresses } from '../store/addresses';
import { useSession } from '../store/session';

export interface Tab {
  id: string;
  label: string;
  icon: string;
}

export interface Session {
  serviceability: ServiceabilityDetails;
  tabs: Tab[];
  storeId?: string;
  outletId?: string;
}

export const sessionLocationKey = (lat: number, lng: number): string =>
  `${lat.toFixed(4)},${lng.toFixed(4)}`;

function exactConfirmedAddress(lat: number, lng: number) {
  const key = sessionLocationKey(lat, lng);
  return useAddresses
    .getState()
    .addresses.find(
      (address) =>
        sessionLocationKey(address.lat, address.lng) === key &&
        address.serverAddressId &&
        address.addressVersion !== undefined &&
        address.serviceabilityDecisionId &&
        address.serviceabilityVersion !== undefined,
    );
}

/**
 * Builds the fixed Phase 1 storefront context from the exact address confirmation already
 * issued by V2-067/V2-014. It never calls the donor `/session` fixture endpoint and never
 * recomputes serviceability from coordinates.
 */
export async function getSession(lat: number, lng: number): Promise<Session> {
  const address = exactConfirmedAddress(lat, lng);
  if (!address || address.serviceable === undefined) {
    throw new ApiError('not_found');
  }

  const serviceable = address.serviceable === true;
  const session: Session = {
    serviceability: {
      serviceabilityStatus: serviceable
        ? ServiceabilityStatus.SERVICEABILITY_STATUS_SERVICEABLE
        : ServiceabilityStatus.SERVICEABILITY_STATUS_NON_SERVICEABLE,
      serviceabilityType: serviceable
        ? ServiceabilityType.SERVICEABILITY_TYPE_REGULAR_SERVICEABLE
        : ServiceabilityType.SERVICEABILITY_TYPE_DEFAULT,
      sla: null,
      banner: null,
      nonServiceableReason: serviceable
        ? NonServiceableReason.NON_SERVICEABLE_REASON_INVALID
        : NonServiceableReason.NON_SERVICEABLE_REASON_OUT_OF_ZONE,
    },
    tabs: [{ id: 'all', label: 'All', icon: 'storefront' }],
    ...(address.storeId ? { storeId: address.storeId } : {}),
    ...(address.outletId ? { outletId: address.outletId } : {}),
  };

  useSession
    .getState()
    .setLastSession(session, sessionLocationKey(lat, lng));
  return session;
}
