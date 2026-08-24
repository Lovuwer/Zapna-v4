import { memo } from 'react';
import type { StyleProp, ViewStyle } from 'react-native';
import Animated, { type AnimatedStyle } from 'react-native-reanimated';
import Svg, {
  Circle,
  Defs,
  G,
  Path,
  Rect,
  Text as SvgText,
  TextPath,
  TSpan,
} from 'react-native-svg';
import {
  ARTERIAL,
  BUILDINGS,
  GREENERY,
  LABELS,
  MINOR,
  POIS,
  SECONDARY,
  SECONDARY_LABELLED,
  WATER,
  WORLD,
} from '../../../api/fixtures/mapWorld';
import { tokens } from '../../../theme/tokens';

/**
 * The map, in full. No Google Maps SDK, no tiles, no key — one hand-drawn <Svg> that the
 * screen pans and zooms with a transform. Roads are *darker* than the base, never white
 * on grey; that inversion is the single tell of a fake map.
 */

/** The world (1080 x 1560 units) rendered at 384/360, so every authored unit is used verbatim. */
export const RENDER_W = 1152;
export const RENDER_H = 1664;

/** Not tokens: these three are the map's own tint ramp and appear nowhere else. */
const GREEN = '#F3F6F2';
const BLOCK_FILL = '#F5F5F7';
const BLOCK_STROKE = '#EFEFF2';
const ROAD_LABEL = '#9A9AA1';

const ROAD = {
  stroke: tokens.color.mapRoad,
  fill: 'none',
  strokeLinecap: 'round',
  strokeLinejoin: 'round',
} as const;

/**
 * Hoisted: the world never changes, so the element is built once and React bails out of
 * reconciling ~60 nodes every time the screen's geocode state ticks.
 */
const WORLD_CONTENT = (
  <>
    <Defs>
      <Path id="mcRoad" d={SECONDARY_LABELLED} />
    </Defs>

    <Rect x={0} y={0} width={WORLD.width} height={WORLD.height} fill={tokens.color.mapBase} />

    {GREENERY.map((d) => (
      <Path key={d} d={d} fill={GREEN} opacity={0.7} />
    ))}

    <Path d={WATER} stroke={tokens.color.mapWater} strokeWidth={4} fill="none" strokeLinecap="round" />

    {MINOR.map((d) => (
      <Path key={d} d={d} strokeWidth={2} {...ROAD} />
    ))}
    {SECONDARY.map((d) => (
      <Path key={d} d={d} strokeWidth={6.5} {...ROAD} />
    ))}
    <Path d={SECONDARY_LABELLED} strokeWidth={6.5} {...ROAD} />
    <Path d={ARTERIAL} strokeWidth={10.5} {...ROAD} />

    {BUILDINGS.map((b) => (
      <Rect
        key={`${b.x}-${b.y}`}
        x={b.x}
        y={b.y}
        width={b.w}
        height={b.h}
        rx={2}
        fill={BLOCK_FILL}
        stroke={BLOCK_STROKE}
        strokeWidth={1}
        transform={`rotate(${b.rot} ${b.x + b.w / 2} ${b.y + b.h / 2})`}
      />
    ))}

    {POIS.map(([x, y]) => (
      <G key={`${x}-${y}`}>
        <Path
          d={`M ${x - 3.2} ${y + 4.8} L ${x} ${y + 10} L ${x + 3.2} ${y + 4.8} Z`}
          fill={tokens.color.surface}
          stroke={tokens.color.mapPoi}
          strokeWidth={1}
        />
        <Circle
          cx={x}
          cy={y}
          r={6}
          fill={tokens.color.surface}
          stroke={tokens.color.mapPoi}
          strokeWidth={1}
        />
        <Circle cx={x} cy={y} r={2} fill={tokens.color.mapPoi} />
      </G>
    ))}

    {LABELS.map((l) => (
      <SvgText
        key={l.lines.join()}
        x={l.x}
        y={l.y}
        fill={tokens.color.mapLabel}
        fontSize={12}
        fontFamily="Figtree_400Regular"
        textAnchor="middle"
        opacity={l.opacity ?? 1}
      >
        {l.lines.map((line, i) => (
          <TSpan key={line} x={l.x} dy={i === 0 ? 0 : 14}>
            {line}
          </TSpan>
        ))}
      </SvgText>
    ))}

    {/* Rides the secondary, so it tilts with the road instead of sitting on top of it. */}
    <SvgText fill={ROAD_LABEL} fontSize={11} fontFamily="Figtree_400Regular">
      <TextPath href="#mcRoad" startOffset="34%">
        <TSpan dy={-5}>MC Road</TSpan>
      </TextPath>
    </SvgText>
  </>
);

const WORLD_SVG = (
  <Svg width={RENDER_W} height={RENDER_H} viewBox={`0 0 ${WORLD.width} ${WORLD.height}`}>
    {WORLD_CONTENT}
  </Svg>
);

interface MapCanvasProps {
  /** The pan/zoom transform. */
  style: StyleProp<AnimatedStyle<ViewStyle>>;
  /** Viewport, so the world stays centred on the pin at tx = ty = 0. */
  width: number;
  height: number;
}

export const MapCanvas = memo(function MapCanvas({ style, width, height }: MapCanvasProps) {
  return (
    <Animated.View
      style={[
        {
          position: 'absolute',
          left: (width - RENDER_W) / 2,
          top: (height - RENDER_H) / 2,
          width: RENDER_W,
          height: RENDER_H,
        },
        style,
      ]}
    >
      {WORLD_SVG}
    </Animated.View>
  );
});

interface MapViewportProps {
  world: readonly [number, number];
  width: number;
  height: number;
}

/**
 * Crops the shared map world around one confirmed pin. Unlike scaling `MapCanvas`, this
 * fills a small preview with neighbourhood detail while keeping the preview tied to the
 * same coordinate system as the interactive map.
 */
export const MapViewport = memo(function MapViewport({
  world,
  width,
  height,
}: MapViewportProps) {
  const viewWidth = 240;
  const viewHeight = viewWidth * (height / width);
  const x = Math.max(
    0,
    Math.min(WORLD.width - viewWidth, world[0] - viewWidth / 2)
  );
  const y = Math.max(
    0,
    Math.min(WORLD.height - viewHeight, world[1] - viewHeight / 2)
  );

  return (
    <Svg
      width={width}
      height={height}
      viewBox={`${x} ${y} ${viewWidth} ${viewHeight}`}
      preserveAspectRatio="xMidYMid slice"
    >
      {WORLD_CONTENT}
    </Svg>
  );
});
