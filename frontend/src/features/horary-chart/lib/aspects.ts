import type { ChartAspect, ChartBody } from '../../../types/chart';
import { ASPECTS, ASPECT_BODY_KINDS } from '../constants';

const sep = (a: number, b: number): number => {
  const d = Math.abs(a - b) % 360;
  return d > 180 ? 360 - d : d;
};

export function computeAspects(bodies: ChartBody[]): ChartAspect[] {
  const pts = bodies.filter((b) => ASPECT_BODY_KINDS.includes(b.kind));
  const out: ChartAspect[] = [];

  for (let i = 0; i < pts.length; i++) {
    for (let j = i + 1; j < pts.length; j++) {
      const A = pts[i];
      const B = pts[j];
      const d = sep(A.lon, B.lon);

      for (const [type, def] of Object.entries(ASPECTS)) {
        const orb = Math.abs(d - def.angle);
        if (orb <= def.orb) {
          out.push({ a: A.id, b: B.id, type, orb, applying: false, exact: orb < 0.1 });
          break;
        }
      }
    }
  }
  return out;
}
