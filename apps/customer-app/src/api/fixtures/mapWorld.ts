// src/api/fixtures/mapWorld.ts

/**
 * The fake map's geometry, authored in a 1080 x 1560 unit world (MapCanvas's viewBox).
 * There is no maps SDK, no tiles and no key — every path here is drawn by hand, and the
 * geography is invented Kerala near the store (src/api/store.ts), never traced.
 *
 * The rule that keeps it from reading as fake: minor roads dead-end and fork
 * asymmetrically. A grid reads as a diagram; a ragged web reads as a town.
 */

export const WORLD = { width: 1080, height: 1560 } as const;

/** The world point under the pin when the camera is home (tx = ty = 0). */
export const WORLD_CENTRE: readonly [number, number] = [540, 780];

/** The one arterial — "MC Road". Stroke 10.5. */
export const ARTERIAL =
  'M 508 300 C 498 400 500 470 519 545 C 540 625 562 662 579 716 ' +
  'C 601 782 613 832 616 882 C 620 938 611 986 618 1042 ' +
  'C 627 1108 651 1152 669 1204 C 690 1264 700 1330 698 1400';

/** Stroke 6.5. */
export const SECONDARY: readonly string[] = [
  'M 360 690 C 430 676 480 668 519 545',
  'M 616 882 C 700 900 780 918 900 906',
  'M 618 1042 C 700 1060 790 1078 900 1090',
  'M 540 1328 C 610 1314 666 1324 722 1352 C 776 1378 828 1382 882 1366',
  'M 560 1486 C 620 1468 682 1462 746 1470 C 808 1478 858 1470 910 1448',
];

/** The secondary that carries the rotated road label — it needs its own id in <Defs>. */
export const SECONDARY_LABELLED = 'M 360 1210 C 440 1200 520 1180 618 1152';

/** The plot web. Stroke 2. Dead ends and asymmetric forks only. */
export const MINOR: readonly string[] = [
  'M 400 560 L 452 548 L 468 500 L 512 492',
  'M 380 820 L 448 806 L 470 760 L 508 752',
  'M 700 500 L 742 470 L 800 468 L 846 500 L 858 560',
  'M 760 1250 L 820 1236 L 880 1252 L 918 1300',
  'M 430 980 L 470 1010 L 466 1064',
  'M 452 548 L 438 610 L 396 628',
  'M 846 500 L 900 486 L 946 512',
  'M 470 760 L 496 700 L 552 692',
  'M 748 918 L 736 968 L 690 986',
  'M 836 912 L 852 962 L 902 970',
  'M 664 1188 L 726 1170 L 748 1122',
  'M 918 1300 L 936 1358',
  'M 508 300 L 448 322 L 424 372',
  'M 640 340 L 596 356 L 572 402 L 512 414',
  'M 592 1250 L 632 1290 L 624 1340',
  'M 742 1280 L 784 1260 L 824 1270 L 842 1320',
  'M 650 1390 L 604 1410 L 576 1450',
  'M 742 1400 L 786 1430 L 838 1420',
  'M 700 1450 L 688 1502',
];

/** The Meenachil. Stroke 4. */
export const WATER =
  'M 360 1180 C 440 1150 470 1120 540 1112 C 620 1102 690 1060 760 1000 ' +
  'C 810 958 860 940 920 936';

/** Soft closed blobs — tint, never a readable shape. */
export const GREENERY: readonly string[] = [
  'M 360 470 C 360 420 400 400 430 412 C 470 424 480 470 470 500 C 458 534 396 534 372 508 C 356 494 356 486 360 470 Z',
  'M 810 1180 C 812 1120 870 1098 918 1116 C 962 1132 976 1188 950 1226 C 924 1264 856 1266 828 1234 C 812 1216 808 1198 810 1180 Z',
  'M 656 640 C 652 606 688 588 716 598 C 748 610 756 648 740 672 C 722 698 678 694 662 670 C 656 660 655 650 656 640 Z',
];

export interface Building {
  x: number;
  y: number;
  w: number;
  h: number;
  /** Degrees. Nothing is axis-aligned; nothing is square to its neighbour. */
  rot: number;
}

/**
 * Blocks clustered 6-14 units off a road, heavy top-left and right, and deliberately
 * empty within ~180 units of the pin — the drop zone stays legible.
 */
export const BUILDINGS: readonly Building[] = [
  { x: 398, y: 470, w: 26, h: 18, rot: 4 },
  { x: 432, y: 452, w: 18, h: 22, rot: -3 },
  { x: 456, y: 496, w: 22, h: 16, rot: 8 },
  { x: 404, y: 520, w: 16, h: 16, rot: -6 },
  { x: 376, y: 566, w: 28, h: 20, rot: 2 },
  { x: 430, y: 592, w: 20, h: 14, rot: -9 },
  { x: 352, y: 640, w: 24, h: 18, rot: -2 },
  { x: 392, y: 660, w: 18, h: 18, rot: 5 },
  { x: 424, y: 350, w: 22, h: 16, rot: 6 },
  { x: 468, y: 322, w: 18, h: 20, rot: -5 },
  { x: 706, y: 470, w: 24, h: 20, rot: -5 },
  { x: 748, y: 444, w: 20, h: 18, rot: 3 },
  { x: 800, y: 440, w: 26, h: 16, rot: -2 },
  { x: 846, y: 472, w: 18, h: 22, rot: 7 },
  { x: 864, y: 524, w: 22, h: 18, rot: -4 },
  { x: 812, y: 544, w: 16, h: 16, rot: 9 },
  { x: 760, y: 528, w: 20, h: 14, rot: -7 },
  { x: 900, y: 560, w: 24, h: 20, rot: 2 },
  { x: 930, y: 604, w: 18, h: 18, rot: -6 },
  { x: 700, y: 860, w: 22, h: 16, rot: 3 },
  { x: 766, y: 872, w: 18, h: 20, rot: -4 },
  { x: 836, y: 882, w: 26, h: 18, rot: 5 },
  { x: 900, y: 866, w: 20, h: 16, rot: -8 },
  { x: 850, y: 936, w: 22, h: 18, rot: -3 },
  { x: 686, y: 1078, w: 24, h: 18, rot: -5 },
  { x: 772, y: 1090, w: 20, h: 16, rot: 4 },
  { x: 862, y: 1104, w: 18, h: 20, rot: -2 },
  { x: 400, y: 1232, w: 26, h: 18, rot: 7 },
  { x: 470, y: 1216, w: 20, h: 16, rot: -4 },
  { x: 790, y: 1272, w: 18, h: 16, rot: -6 },
  { x: 606, y: 1272, w: 22, h: 16, rot: 6 },
  { x: 648, y: 1302, w: 18, h: 20, rot: -5 },
  { x: 768, y: 1320, w: 24, h: 16, rot: 7 },
  { x: 814, y: 1344, w: 18, h: 18, rot: -4 },
  { x: 594, y: 1408, w: 24, h: 18, rot: 5 },
  { x: 778, y: 1410, w: 20, h: 16, rot: -6 },
  { x: 824, y: 1440, w: 22, h: 18, rot: 4 },
  { x: 636, y: 1478, w: 18, h: 16, rot: -7 },
];

export interface MapLabel {
  x: number;
  y: number;
  /** Up to 2 lines, centred on x. */
  lines: readonly string[];
  opacity?: number;
}

export const LABELS: readonly MapLabel[] = [
  // Partly under the arterial, so it fades back rather than fighting the road.
  { x: 500, y: 545, lines: ['Chungam', 'Junction'], opacity: 0.55 },
  { x: 960, y: 570, lines: ['Marian Residency'] },
  { x: 960, y: 930, lines: ['Nagampadam', 'Market'] },
  { x: 555, y: 1180, lines: ['Kodimatha', 'Boat Jetty'] },
];

/** Two markers only — more and the world starts to look generated. */
export const POIS: readonly (readonly [number, number])[] = [
  [720, 1180],
  [866, 858],
];
