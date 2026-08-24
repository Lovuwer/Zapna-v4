import { useCallback, useEffect, useMemo, useRef } from 'react';
import {
  useMutation,
  useQuery,
  useQueryClient,
  type QueryClient,
  type QueryKey,
} from '@tanstack/react-query';

import {
  CartApiError,
  getCartSnapshot,
  replaceCartDesiredList,
} from '../../api/cart';
import type { CartSnapshot } from '../../api/cart-contract';
import type { CartLine } from '../../api/types';
import {
  cartLocationKey,
  type CartCoordinates,
} from '../../lib/cartSnapshot';
import {
  cartBillState,
  type CartBillState,
} from '../../store/cartBillState';
import { desiredLinesFromSnapshot, useCart } from '../../store/cart';
import { useAddresses } from '../../store/addresses';
import { useSession } from '../../store/session';

const CART_IDEMPOTENCY_SESSION = `${Date.now().toString(36)}-${Math.random()
  .toString(36)
  .slice(2)}`;

export interface CartQueryData {
  /** The complete authoritative response. No server response is mirrored into Zustand. */
  snapshot: CartSnapshot;
  /** Desired-list identity answered by `snapshot`. */
  confirmedFingerprint?: string;
  /** Desired-list identity currently being replaced. */
  reconcilingFingerprint?: string;
  /** Desired-list identity whose latest replacement failed. */
  failedFingerprint?: string;
}

interface CartReconciliationVariables {
  queryKey: QueryKey;
  cacheIdentity: string;
  locationKey: string;
  storeId: string;
  outletId: string;
  lines: CartLine[];
  generation: number;
  fingerprint: string;
  base: CartSnapshot;
}

export interface CartQueryState {
  snapshot: CartSnapshot | undefined;
  billState: CartBillState;
  syncing: boolean;
  syncFailed: boolean;
  retry(): void;
}

function useCurrentCartScope(
  coordinates: CartCoordinates | undefined,
): { storeId: string; outletId: string } | undefined {
  const selectedAddress = useAddresses((state) =>
    state.addresses.find((address) => address.id === state.selectedId),
  );
  const lastSession = useSession((state) => state.lastSession);
  const lastSessionKey = useSession((state) => state.lastSessionKey);
  const locationKey =
    coordinates === undefined ? undefined : cartLocationKey(coordinates);
  const selectedLocationKey =
    selectedAddress === undefined
      ? undefined
      : cartLocationKey({
          lat: selectedAddress.lat,
          lng: selectedAddress.lng,
        });

  return useMemo(() => {
    if (
      selectedAddress?.serviceable === true &&
      selectedAddress.storeId &&
      selectedAddress.outletId &&
      selectedLocationKey === locationKey
    ) {
      return {
        storeId: selectedAddress.storeId,
        outletId: selectedAddress.outletId,
      };
    }
    return lastSessionKey === locationKey &&
      lastSession?.storeId !== undefined &&
      lastSession.outletId !== undefined
      ? { storeId: lastSession.storeId, outletId: lastSession.outletId }
      : undefined;
  }, [
    lastSession,
    lastSessionKey,
    locationKey,
    selectedAddress,
    selectedLocationKey,
  ]);
}

export function cartQueryKey(
  cacheIdentity: string,
  coordinates: CartCoordinates | undefined
): readonly ['cart', 'snapshot', string, string | null] {
  return [
    'cart',
    'snapshot',
    cacheIdentity,
    coordinates === undefined ? null : cartLocationKey(coordinates),
  ];
}

/**
 * Identifies the complete desired-list intent. Opaque line and store ids are included so
 * duplicate product/variant rows in different shipments never collapse into one mutation.
 */
export function cartDesiredFingerprint(lines: readonly CartLine[]): string {
  return JSON.stringify(
    lines.map((line) => [
      line.lineId ?? null,
      line.storeId ?? null,
      line.productId,
      line.variantId,
      line.qty,
    ])
  );
}

export function shouldAdoptReconciliation(
  activeCacheIdentity: string,
  activeLocationKey: string | undefined,
  currentGeneration: number,
  currentFingerprint: string,
  variables: Pick<
    CartReconciliationVariables,
    'cacheIdentity' | 'locationKey' | 'generation' | 'fingerprint'
  >
): boolean {
  return (
    activeCacheIdentity === variables.cacheIdentity &&
    activeLocationKey === variables.locationKey &&
    currentGeneration === variables.generation &&
    currentFingerprint === variables.fingerprint
  );
}

export function reconciliationOwnsCacheWrite(
  data: CartQueryData | undefined,
  variables: Pick<CartReconciliationVariables, 'fingerprint'>
): boolean {
  return data?.reconcilingFingerprint === variables.fingerprint;
}

function setCartQueryData(
  queryClient: QueryClient,
  queryKey: QueryKey,
  update: (data: CartQueryData) => CartQueryData
): void {
  queryClient.setQueryData<CartQueryData>(queryKey, (current) =>
    current === undefined ? current : update(current)
  );
}

class ObsoleteCartReconciliationError extends Error {
  constructor() {
    super('cart reconciliation was superseded');
    this.name = 'ObsoleteCartReconciliationError';
  }
}

function useCartSnapshotQuery(
  cacheIdentity: string,
  coordinates: CartCoordinates | undefined,
  scope: { storeId: string; outletId: string } | undefined
) {
  const locationKey =
    coordinates === undefined ? undefined : cartLocationKey(coordinates);

  return useQuery({
    queryKey: cartQueryKey(cacheIdentity, coordinates),
    enabled: locationKey !== undefined && scope !== undefined,
    staleTime: Number.POSITIVE_INFINITY,
    queryFn: async ({ signal }): Promise<CartQueryData> => ({
      snapshot: await getCartSnapshot(
        {
          cacheIdentity,
          locationKey: locationKey!,
          storeId: scope!.storeId,
          outletId: scope!.outletId,
        },
        { signal }
      ),
    }),
  });
}

/** Read-only projection used by Cart, the cart pill, and payment handoff. */
export function useCartQueryState(
  coordinates: CartCoordinates | undefined
): CartQueryState {
  const queryClient = useQueryClient();
  const cacheIdentity = useSession((state) => state.cacheIdentity);
  const scope = useCurrentCartScope(coordinates);
  const query = useCartSnapshotQuery(cacheIdentity, coordinates, scope);
  const lines = useCart((state) => state.lines);
  const fingerprint = useMemo(
    () => cartDesiredFingerprint(lines),
    [lines]
  );
  const data = query.data;
  const queryFailed = query.isError && data === undefined;
  const syncFailed =
    queryFailed || data?.failedFingerprint === fingerprint;
  const syncing =
    query.isFetching ||
    Boolean(
      data &&
        data.confirmedFingerprint !== fingerprint &&
        data.failedFingerprint !== fingerprint
    );
  const billState = cartBillState({
    snapshot: data?.snapshot,
    currentFingerprint: fingerprint,
    confirmedFingerprint: data?.confirmedFingerprint,
    syncing,
    syncFailed,
  });

  const retry = useCallback(() => {
    const key = cartQueryKey(cacheIdentity, coordinates);
    const current = queryClient.getQueryData<CartQueryData>(key);
    if (current === undefined) {
      void query.refetch();
      return;
    }
    setCartQueryData(queryClient, key, (value) => ({
      ...value,
      reconcilingFingerprint: undefined,
      failedFingerprint: undefined,
    }));
  }, [cacheIdentity, coordinates, query, queryClient]);

  return {
    snapshot: data?.snapshot,
    billState,
    syncing,
    syncFailed,
    retry,
  };
}

/**
 * The one mutation owner. Query keys partition location A from B, and every callback writes
 * only the key carried by its own variables; a late A response therefore cannot become B's bill.
 */
export function useCartReconciliation(
  coordinates: CartCoordinates | undefined
): void {
  const queryClient = useQueryClient();
  const cacheIdentity = useSession((state) => state.cacheIdentity);
  const requestedLocationKey =
    coordinates === undefined ? undefined : cartLocationKey(coordinates);
  const scope = useCurrentCartScope(coordinates);
  const query = useCartSnapshotQuery(cacheIdentity, coordinates, scope);
  const lines = useCart((state) => state.lines);
  const generation = useCart((state) => state.generation);
  const fingerprint = useMemo(
    () => cartDesiredFingerprint(lines),
    [lines]
  );
  const activeLocationKey = useRef<string | undefined>(undefined);
  const activeCacheIdentity = useRef(cacheIdentity);
  activeCacheIdentity.current = cacheIdentity;
  activeLocationKey.current =
    coordinates === undefined ? undefined : cartLocationKey(coordinates);

  const mutation = useMutation({
    mutationKey: ['cart', 'reconcile'],
    // A user-visible retry starts a fresh reconciliation. Automatic retries could replay an
    // intent that has already been superseded by a newer generation.
    retry: false,
    mutationFn: async (
      variables: CartReconciliationVariables
    ): Promise<CartSnapshot> => {
      const send = (base: CartSnapshot) =>
        replaceCartDesiredList({
          ...(base.cartId === undefined ? {} : { cartId: base.cartId }),
          baseRevision: base.revision,
          idempotencyKey: `cart:${CART_IDEMPOTENCY_SESSION}:${variables.generation}:${variables.locationKey}`,
          cacheIdentity: variables.cacheIdentity,
          locationKey: variables.locationKey,
          storeId: variables.storeId,
          outletId: variables.outletId,
          items: variables.lines.map((line) => ({
            ...(line.lineId === undefined ? {} : { lineId: line.lineId }),
            productId: line.productId,
            variantId: line.variantId,
            ...(line.storeId === undefined ? {} : { storeId: line.storeId }),
            desiredQuantity: line.qty,
          })),
        });

      try {
        return await send(variables.base);
      } catch (error) {
        if (
          !(error instanceof CartApiError) ||
          error.code !== 'revision_conflict'
        ) {
          throw error;
        }
        const fresh = await getCartSnapshot({
          cacheIdentity: variables.cacheIdentity,
          locationKey: variables.locationKey,
          storeId: variables.storeId,
          outletId: variables.outletId,
        });
        const current = useCart.getState();
        if (
          !shouldAdoptReconciliation(
            useSession.getState().cacheIdentity,
            activeLocationKey.current,
            current.generation,
            cartDesiredFingerprint(current.lines),
            variables
          )
        ) {
          throw new ObsoleteCartReconciliationError();
        }
        return send(fresh);
      }
    },
    onSuccess: (snapshot, variables) => {
      const current = useCart.getState();
      const pending = queryClient.getQueryData<CartQueryData>(
        variables.queryKey
      );
      // A newer same-partition intent replaced this marker while the request was in flight.
      // Its response, not this late response, owns the authoritative cache write.
      if (
        !reconciliationOwnsCacheWrite(pending, variables) ||
        !shouldAdoptReconciliation(
          activeCacheIdentity.current,
          activeLocationKey.current,
          current.generation,
          cartDesiredFingerprint(current.lines),
          variables
        )
      ) {
        return;
      }

      const adoptedLines = desiredLinesFromSnapshot(snapshot);
      const adoptedFingerprint = cartDesiredFingerprint(adoptedLines);
      queryClient.setQueryData<CartQueryData>(variables.queryKey, {
        snapshot,
        confirmedFingerprint: adoptedFingerprint,
      });
      current.adoptReconciledSnapshot(snapshot, variables.generation);
    },
    onError: (error, variables) => {
      if (error instanceof ObsoleteCartReconciliationError) return;
      setCartQueryData(queryClient, variables.queryKey, (current) =>
        current.reconcilingFingerprint === variables.fingerprint
          ? {
              ...current,
              reconcilingFingerprint: undefined,
              failedFingerprint: variables.fingerprint,
            }
          : current
      );
    },
  });

  useEffect(() => {
    const data = query.data;
    if (
      coordinates === undefined ||
      scope === undefined ||
      data === undefined ||
      data.confirmedFingerprint !== undefined ||
      generation !== 0 ||
      lines.length !== 0
    ) {
      return;
    }

    const adoptedLines = desiredLinesFromSnapshot(data.snapshot);
    const adoptedFingerprint = cartDesiredFingerprint(adoptedLines);
    useCart.getState().adoptReconciledSnapshot(data.snapshot, generation);
    queryClient.setQueryData<CartQueryData>(
      cartQueryKey(cacheIdentity, coordinates),
      {
        snapshot: data.snapshot,
        confirmedFingerprint: adoptedFingerprint,
      }
    );
  }, [
    cacheIdentity,
    coordinates,
    generation,
    lines.length,
    query.data,
    queryClient,
    scope,
  ]);

  useEffect(() => {
    const data = query.data;
    if (coordinates === undefined || scope === undefined || data === undefined) return;
    // The preceding effect adopts a first-load server cart. Do not race that adoption with
    // an empty desired-list replacement from the same render.
    if (
      generation === 0 &&
      lines.length === 0 &&
      data.confirmedFingerprint === undefined
    ) {
      return;
    }
    if (
      data.confirmedFingerprint === fingerprint ||
      data.reconcilingFingerprint === fingerprint ||
      data.failedFingerprint === fingerprint
    ) {
      return;
    }

    const queryKey = cartQueryKey(cacheIdentity, coordinates);
    const locationKey = cartLocationKey(coordinates);
    setCartQueryData(queryClient, queryKey, (current) => ({
      ...current,
      reconcilingFingerprint: fingerprint,
      failedFingerprint: undefined,
    }));
    const variables: CartReconciliationVariables = {
      queryKey,
      cacheIdentity,
      locationKey,
      storeId: scope.storeId,
      outletId: scope.outletId,
      lines: [...lines],
      generation,
      fingerprint,
      base: data.snapshot,
    };
    void queryClient
      .cancelQueries({ queryKey, exact: true })
      .then(() => mutation.mutate(variables));
  }, [
    cacheIdentity,
    coordinates,
    fingerprint,
    generation,
    lines,
    mutation,
    query.data,
    queryClient,
    scope,
  ]);
}
