const outer = ['uranus', 'neptune', 'pluto'];
export const planetPresets = { slow: ['jupiter', 'saturn', ...outer], outer };
export const planets = ['sun', 'moon', 'mercury', 'venus', 'mars', ...planetPresets.slow];
export const targets = [...planets, 'north_node', 'south_node', 'asc', 'mc', 'chiron', 'mean_lilith'];
export const aspects = ['conjunction', 'sextile', 'square', 'trine', 'opposition'] as const;
export type Orbs = Record<typeof aspects[number], number>;

export interface Profile {
  id: string;
  name: string;
  date: string;
  time: string;
  city: string;
  latitude: number;
  longitude: number;
  timezone: string;
  calendarZone: string;
  houseSystem: string;
  fold: string;
}

export interface Pass {
  id: string;
  at: number;
  longitude: number;
  motion: string;
  number: number;
  total: number;
  group: string;
}

export interface Interval {
  id: string;
  planet: string;
  natal: { id: string; longitude: number; sign: number; house: number };
  aspect: string;
  angle: number;
  orb: number;
  start?: number | null;
  end?: number | null;
  passes: Pass[];
}

export interface Calendar {
  months: number[];
  intervals: Interval[];
}

export interface Entry {
  interval: Interval;
  pass?: Pass;
  exactOnDay?: boolean;
  at: number;
}
