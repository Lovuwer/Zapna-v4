import { Pressable, Text, View } from 'react-native';
import { Skeleton } from '../ui/Skeleton';
import { ErrorGenericArt } from '../illustrations';

export const SEARCH_ERROR_TITLES = {
  timeout: 'Search is taking too long',
  unavailable: 'Search is unavailable right now',
} as const;

export function SearchErrorState({
  timeout,
  onRetry,
}: {
  timeout: boolean;
  onRetry: () => void;
}) {
  return (
    <View className="flex-1 items-center justify-center px-8" style={{ paddingBottom: 60 }}>
      <ErrorGenericArt />
      <Text className="font-figBold text-ink text-lg text-center mt-4">
        {SEARCH_ERROR_TITLES[timeout ? 'timeout' : 'unavailable']}
      </Text>
      <Text className="font-fig text-ink2 text-sm text-center mt-2">
        {timeout ? 'Check your connection and try again.' : 'Please try that search again.'}
      </Text>
      <Pressable
        onPress={onRetry}
        accessibilityRole="button"
        accessibilityLabel="Retry search"
        className="bg-primary rounded-btn px-8 py-3 mt-5"
      >
        <Text className="font-figBold text-onPrimary text-base">Retry</Text>
      </Pressable>
    </View>
  );
}

export function SuggestionSkeleton() {
  return (
    <View className="px-4 pt-4" style={{ gap: 16 }}>
      {[0, 1, 2, 3, 4].map((row) => (
        <View key={row} className="flex-row items-center" style={{ gap: 12 }}>
          <Skeleton className="h-10 w-10 rounded-card" />
          <Skeleton className={row % 2 ? 'h-4 w-44 rounded-card' : 'h-4 w-56 rounded-card'} />
        </View>
      ))}
    </View>
  );
}

export function SearchGridSkeleton({ cardWidth }: { cardWidth: number }) {
  return (
    <View className="flex-row flex-wrap px-4 pt-3" style={{ gap: 12 }}>
      {[0, 1, 2, 3, 4, 5].map((cell) => (
        <View key={cell} style={{ width: cardWidth }}>
          <Skeleton className="aspect-square w-full rounded-card" />
          <Skeleton className="h-3 w-4/5 rounded-card mt-3" />
          <Skeleton className="h-3 w-3/5 rounded-card mt-2" />
        </View>
      ))}
    </View>
  );
}

export function SearchLandingSkeleton() {
  return (
    <View className="px-4 pt-7">
      <Skeleton className="h-5 w-32 rounded-card" />
      <View className="flex-row mt-4" style={{ gap: 12 }}>
        {[0, 1, 2].map((cell) => (
          <Skeleton key={cell} className="h-36 flex-1 rounded-card" />
        ))}
      </View>
      <Skeleton className="h-5 w-56 rounded-card mt-8" />
      <View className="flex-row mt-4" style={{ gap: 12 }}>
        {[0, 1, 2].map((cell) => (
          <Skeleton key={cell} className="h-36 flex-1 rounded-card" />
        ))}
      </View>
    </View>
  );
}
