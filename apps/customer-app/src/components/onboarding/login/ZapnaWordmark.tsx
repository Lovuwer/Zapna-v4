import Svg, { Path, Rect } from 'react-native-svg';
import { tokens } from '../../../theme/tokens';

/**
 * "zapna" — pure geometry, no font dependency (blueprint §5A.6). Single-storey lowercase
 * on a strict 44-unit module: round letters are true 44-unit circles, counters are r 9,
 * so every wall is 22 − 9 = 13 units. Authored in a 236 x 60 viewBox, baseline at y 44,
 * rendered at 252 x 64 — which realises the 47 dp x-height and 13.9 dp stroke.
 *
 * A glyph's bowl and its stem are separate elements on purpose: merging them into one
 * `evenodd` path would XOR the overlap into a hole.
 */
export function ZapnaWordmark() {
  const fill = tokens.color.surface;

  return (
    <Svg width={252} height={64} viewBox="0 0 236 60" fill="none">
      {/* z — two 13-unit bars joined by a shallow diagonal */}
      <Path d="M0 0 H44 V13 L14 31 H44 V44 H0 V31 L30 13 H0 Z" fill={fill} />

      {/* a @48 — bowl + full-height right stem, tangent at x=79 */}
      <Path
        fillRule="evenodd"
        d="M70 0 A22 22 0 1 0 70 44 A22 22 0 1 0 70 0 Z M70 13 A9 9 0 1 0 70 31 A9 9 0 1 0 70 13 Z"
        fill={fill}
      />
      <Rect x={79} y={0} width={13} height={44} fill={fill} />

      {/* p @96 — same bowl; the left stem descends 16 below the baseline */}
      <Rect x={96} y={0} width={13} height={60} fill={fill} />
      <Path
        fillRule="evenodd"
        d="M118 0 A22 22 0 1 0 118 44 A22 22 0 1 0 118 0 Z M118 13 A9 9 0 1 0 118 31 A9 9 0 1 0 118 13 Z"
        fill={fill}
      />

      {/* n @144 — left stem + shoulder arch + right half-stem */}
      <Rect x={144} y={0} width={13} height={44} fill={fill} />
      <Path d="M144 22 A22 22 0 0 1 188 22 L175 22 A9 9 0 0 0 157 22 Z" fill={fill} />
      <Rect x={175} y={22} width={13} height={22} fill={fill} />

      {/* a @192 */}
      <Path
        fillRule="evenodd"
        d="M214 0 A22 22 0 1 0 214 44 A22 22 0 1 0 214 0 Z M214 13 A9 9 0 1 0 214 31 A9 9 0 1 0 214 13 Z"
        fill={fill}
      />
      <Rect x={223} y={0} width={13} height={44} fill={fill} />
    </Svg>
  );
}
