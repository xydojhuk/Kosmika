export const VIEW = 1000;
export const CX = 500;
export const CY = 500;

export const R_OUT = 380;
export const R_IN = 345;
export const R_CIRCLE_OUT = 260;
export const R_CIRCLE_IN = 256;
export const R_ASPECT = 256;

export const PLANET_LEVELS = [286, 322];
export const PLANET_GLYPH_SIZE = 26;
export const MIN_PLANET_SEP = 7.5;

export const DEGREE_MODE: 'floor' | 'ceil' = 'ceil';

export const HIDDEN_BODIES: string[] = ['part_of_spirit'];

export const ASPECT_SOURCE: 'auto' | 'engine' | 'computed' = 'auto';

export const ASPECT_BODY_KINDS: string[] = ['planet', 'centaur'];

export interface AspectDef {
  angle: number;
  orb: number;
  color: string;
  line: boolean;
  symbol: boolean;
}

const RED = '#d93a42';
const BLACK = '#2a2a2a';

export const ASPECTS: Record<string, AspectDef> = {
  conjunction: { angle: 0, orb: 5, color: BLACK, line: false, symbol: false },
  sextile: { angle: 60, orb: 5, color: RED, line: true, symbol: true },
  square: { angle: 90, orb: 5, color: BLACK, line: true, symbol: true },
  trine: { angle: 120, orb: 6, color: RED, line: true, symbol: true },
  opposition: { angle: 180, orb: 5, color: BLACK, line: true, symbol: false },
};

export const CONJUNCTION_ELLIPSE_ORB = -1;
export const ELLIPSE_COLOR = '#1f2fb5';

export const PLANET_COLOR = '#151515';
export const BODY_COLORS: Record<string, string> = {};

export const INK = '#111111';
export const GRAY_LINE = '#8f8f8f';
export const CIRCLE_GRAY = '#9c9c9c';

export const ELEMENT_COLORS: string[] = ['#fe0000', '#ffa521', '#9b9bff', '#58cd03'];

export const AXIS_COLORS = {
  asc: '#e8403a',
  dsc: '#3340c8',
  mc: '#f6ee6a',
  ic: '#62e03a',
};

export const ROMAN = ['I', 'II', 'III', 'IV', 'V', 'VI', 'VII', 'VIII', 'IX', 'X', 'XI', 'XII'];

export const AXIS_BY_HOUSE: Record<number, string> = { 1: 'As', 4: 'Ic', 7: 'Ds', 10: 'Mc' };
export const AXIS_COLOR_BY_HOUSE: Record<number, string> = {
  1: AXIS_COLORS.asc,
  4: AXIS_COLORS.ic,
  7: AXIS_COLORS.dsc,
  10: AXIS_COLORS.mc,
};

export const SIGN_NAMES = [
  'aries', 'taurus', 'gemini', 'cancer', 'leo', 'virgo',
  'libra', 'scorpio', 'sagittarius', 'capricorn', 'aquarius', 'pisces',
];

export const SCALE_VIEW_W = 1000;
export const SCALE_VIEW_H = 170;
export const SCALE_X_LEFT = 55;
export const SCALE_X_RIGHT = 945;
export const SCALE_AXIS_Y = 92;

export const SCALE_TOP_GLYPH_Y = 44;
export const SCALE_TOP_SIGN_Y = 72;
export const SCALE_TOP_RETRO_Y = 21;

export const SCALE_BOT_GLYPH_Y = 122;
export const SCALE_BOT_SIGN_Y = 150;
export const SCALE_BOT_RETRO_Y = 104;

export const SCALE_GLYPH_SIZE = 22;
export const SCALE_SIGN_SIZE = 15;
export const SCALE_MIN_GAP_X = 34;
export const RETRO_ARROW_COLOR = '#2e7d32';

export const SCALE_TOP_KINDS: string[] = ['planet'];
export const SCALE_BOTTOM_KINDS: string[] = ['node'];
export const SCALE_INCLUDED_IDS: string[] = [
  'sun', 'moon', 'mercury', 'venus', 'mars', 'jupiter',
  'saturn', 'uranus', 'neptune', 'pluto', 'north_node',
];
