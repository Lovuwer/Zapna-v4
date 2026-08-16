import type {
  CustomerLocationSuggestion,
  CustomerResolvedLocation,
} from '../../api/customer-location';

export interface PlaceSearchResult {
  id: string;
  placeId: string;
  sessionToken: string;
  name: string;
  sub: string;
  fullText: string;
}

let pendingPlaceSelection: CustomerResolvedLocation | null = null;

export function setPendingPlaceSelection(
  place: CustomerResolvedLocation,
): void {
  pendingPlaceSelection = place;
}

export function consumePendingPlaceSelection(): CustomerResolvedLocation | null {
  const place = pendingPlaceSelection;
  pendingPlaceSelection = null;
  return place;
}

export function toPlaceSearchResult(
  suggestion: CustomerLocationSuggestion,
): PlaceSearchResult {
  return {
    id: suggestion.placeId,
    placeId: suggestion.placeId,
    sessionToken: suggestion.sessionToken,
    name: suggestion.primaryText,
    sub: suggestion.secondaryText,
    fullText: suggestion.fullText,
  };
}
