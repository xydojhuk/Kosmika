export type BodyKind = 'planet' | 'centaur' | 'node' | 'lilith' | 'lot';

export type AspectType =
  | 'conjunction'
  | 'opposition'
  | 'square'
  | 'trine'
  | 'sextile'
  | 'quincunx';

export interface ChartMeta {
  city?: string;
  cityRussian?: string;
  latitude: number;
  longitude: number;
  timezone?: string;
  utcOffsetMinutes?: number;
  localTime: string;
  utcTime: string;
  houseSystem?: string;
  deltaT?: number;
}

export interface ChartAngles {
  asc: number;
  mc: number;
  dsc: number;
  ic: number;
}

export interface ChartBody {
  id: string;
  name?: string;
  kind: BodyKind;
  lon: number;
  sign: number;
  signDeg: number;
  signMin: number;
  house: number;
  retrograde: boolean;
  speed: number;
}

export interface ChartAspect {
  a: string;
  b: string;
  type: AspectType | string;
  orb: number;
  applying: boolean;
  exact: boolean;
  separating?: boolean;
  maxOrb?: number;
  perfectionFound?: boolean;
  daysUntilPerfection?: number;
}

export interface ChartEvent {
  longitude: number;
  fromSign: number;
  toSign: number;
  a: string;
  b: string;
  type: string;
  localTime: string;
  offsetSeconds: number;
  orb: number;
}

export interface ChartData {
  meta: ChartMeta;
  angles: ChartAngles;
  houses: number[];
  bodies: ChartBody[];
  aspects: ChartAspect[];
  chartAspects?: ChartAspect[];
  events?: ChartEvent[];
  sect?: 'day' | 'night';
  warnings?: string[];
}
