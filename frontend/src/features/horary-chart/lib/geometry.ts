import { DEGREE_MODE } from '../constants';

export const rad = (d: number): number => (d * Math.PI) / 180;
export const norm = (d: number): number => ((d % 360) + 360) % 360;

export interface Point {
  x: number;
  y: number;
}

export type Projector = (lon: number, r: number) => Point;

export function makeProjector(ascLon: number, cx: number, cy: number): Projector {
  return (lon, r) => {
    const a = rad(180 + (lon - ascLon));
    return { x: cx + r * Math.cos(a), y: cy - r * Math.sin(a) };
  };
}

const f = (n: number): number => +n.toFixed(2);

export function sectorPath(P: Projector, lon1: number, lon2: number, rOut: number, rIn: number): string {
  const a = P(lon1, rOut);
  const b = P(lon2, rOut);
  const c = P(lon2, rIn);
  const d = P(lon1, rIn);
  return [
    `M ${f(a.x)} ${f(a.y)}`,
    `A ${rOut} ${rOut} 0 0 0 ${f(b.x)} ${f(b.y)}`,
    `L ${f(c.x)} ${f(c.y)}`,
    `A ${rIn} ${rIn} 0 0 1 ${f(d.x)} ${f(d.y)}`,
    'Z',
  ].join(' ');
}

export function degInSign(lon: number): number {
  const v = norm(lon) % 30;
  return DEGREE_MODE === 'ceil' ? Math.ceil(v) : Math.floor(v);
}

export const angDist = (a: number, b: number): number => {
  const d = Math.abs(norm(a) - norm(b));
  return d > 180 ? 360 - d : d;
};

export function assignLevels(lons: number[], minSep: number, levels: number): number[] {
  const order = lons.map((_, i) => i).sort((a, b) => norm(lons[a]) - norm(lons[b]));
  const placed: number[][] = Array.from({ length: levels }, () => []);
  const result: number[] = new Array(lons.length).fill(0);

  for (const i of order) {
    let lvl = 0;
    while (lvl < levels - 1 && placed[lvl].some((l) => angDist(l, lons[i]) < minSep)) lvl++;
    placed[lvl].push(lons[i]);
    result[i] = lvl;
  }
  return result;
}
