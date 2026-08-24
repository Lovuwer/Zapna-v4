import { Pressable, Text, View } from 'react-native';

import { tokens } from '../../theme/tokens';

interface FeedErrorStateProps {
  message?: string;
  onRetry: () => void;
}

/**
 * Transport/decode failures have no evidence-backed visible copy. In that case the boundary
 * exposes only the required retry action; HTTP failures may add control-plane-authored text.
 */
export function FeedErrorState({ message, onRetry }: FeedErrorStateProps) {
  const serverMessage = message?.trim() || undefined;

  return (
    <View
      style={styles.container}
      accessibilityRole="alert"
      accessibilityLiveRegion="assertive"
      accessibilityLabel={serverMessage ?? 'Retry'}
    >
      {serverMessage ? (
        <Text selectable className="font-figSemi" style={styles.message}>
          {serverMessage}
        </Text>
      ) : null}
      <Pressable
        accessibilityRole="button"
        accessibilityLabel="Retry"
        onPress={onRetry}
        style={({ pressed }) => [
          styles.retry,
          pressed ? styles.retryPressed : undefined,
        ]}
      >
        <Text className="font-figBold" style={styles.retryText}>
          Retry
        </Text>
      </Pressable>
    </View>
  );
}

const styles = {
  container: {
    flex: 1,
    alignItems: 'center',
    justifyContent: 'center',
    paddingHorizontal: tokens.space.feedEdge,
  },
  message: {
    color: tokens.color.ink,
    fontSize: tokens.type.emptyStateTitle.size,
    lineHeight: tokens.type.emptyStateTitle.lh,
    letterSpacing: tokens.type.emptyStateTitle.ls,
    textAlign: 'center',
  },
  retry: {
    minHeight: tokens.size.control,
    alignItems: 'center',
    justifyContent: 'center',
    marginTop: tokens.space.gridRowGap,
    paddingHorizontal: tokens.space.screenHorizontal,
    borderRadius: tokens.radius.btn,
    backgroundColor: tokens.color.primary,
  },
  retryPressed: {
    opacity: tokens.opacity.pressed,
  },
  retryText: {
    color: tokens.color.onPrimary,
    fontSize: tokens.type.body1.size,
    lineHeight: tokens.type.body1.lh,
    letterSpacing: tokens.type.body1.ls,
  },
} as const;
