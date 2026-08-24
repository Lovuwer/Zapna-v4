import type { CardInfo } from '../../api/envelope';
import { CardInfoRenderer, type FeedRendererProps } from './registry';

type FeedCardProps = FeedRendererProps & {
  cardInfo: CardInfo;
};

/** Thin feed boundary; all Any decoding and GridWidget unwrapping lives in the registry. */
export function FeedCard(props: FeedCardProps) {
  return <CardInfoRenderer {...props} />;
}
