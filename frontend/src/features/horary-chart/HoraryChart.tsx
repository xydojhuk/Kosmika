import { useMemo } from 'react';
import type { ReactNode } from 'react';
import type { ChartAspect, ChartData } from '../../types/chart';
import {
  VIEW, CX, CY,
  R_OUT, R_IN, R_CIRCLE_OUT, R_CIRCLE_IN, R_ASPECT,
  PLANET_LEVELS, PLANET_GLYPH_SIZE, MIN_PLANET_SEP,
  HIDDEN_BODIES, ASPECT_SOURCE, ASPECTS,
  CONJUNCTION_ELLIPSE_ORB, ELLIPSE_COLOR,
  INK, PLANET_COLOR, BODY_COLORS, GRAY_LINE, CIRCLE_GRAY, ELEMENT_COLORS,
  ROMAN, AXIS_BY_HOUSE, AXIS_COLOR_BY_HOUSE, SIGN_NAMES,
} from './constants';
import {
  makeProjector, sectorPath, degInSign, assignLevels,
} from './lib/geometry';
import { computeAspects } from './lib/aspects';
import { Glyph, hasGlyph } from './glyphs/Glyph';
import './HoraryChart.css';
import { useLanguage } from '../../hooks/useLanguage';
import DegreeScale from './DegreeScale';

interface HouseLabelProps {
  x: number;
  y: number;
  anchor: 'start' | 'middle' | 'end';
  main: string;
  sup: number;
}

function HouseLabel({ x, y, anchor, main, sup }: HouseLabelProps) {
  return (
    <text x={x} y={y} textAnchor={anchor} dominantBaseline="central" className="hc-text" fontSize={18}>
      {main}
      <tspan dx={2} dy={-7} fontSize={13}>
        {sup}
      </tspan>
    </text>
  );
}

const anchorFor = (x: number): 'start' | 'middle' | 'end' =>
  x > CX + 40 ? 'start' : x < CX - 40 ? 'end' : 'middle';

interface HoraryChartProps {
  data: ChartData | null | undefined;
}

export default function HoraryChart({ data }: HoraryChartProps) {
  const { t } = useLanguage();
  const model = useMemo(() => {
    if (!data) return null;
    const { meta, angles, houses = [], bodies = [] } = data;
    const asc = angles?.asc ?? houses[0] ?? 0;
    const P = makeProjector(asc, CX, CY);

    const visible = bodies.filter((b) => !HIDDEN_BODIES.includes(b.id));
    const levels = assignLevels(visible.map((b) => b.lon), MIN_PLANET_SEP, PLANET_LEVELS.length);
    const items = visible.map((b, i) => ({ ...b, level: levels[i] }));

    let aspects: ChartAspect[];
    if (ASPECT_SOURCE === 'engine') aspects = data.aspects ?? [];
    else if (ASPECT_SOURCE === 'auto' && data.chartAspects) aspects = data.chartAspects;
    else aspects = computeAspects(bodies);

    return { meta, houses, items, aspects, P };
  }, [data]);

  if (!model) return null;
  const { houses, items, aspects, P } = model;
  const byId = Object.fromEntries(items.map((b) => [b.id, b]));

  const ticks: ReactNode[] = [];
  for (let d = 0; d < 360; d++) {
    const major = d % 5 === 0;
    const a = P(d, R_CIRCLE_OUT);
    const b = P(d, R_CIRCLE_IN);
    ticks.push(
      <line
        key={d}
        x1={a.x} y1={a.y} x2={b.x} y2={b.y}
        stroke={CIRCLE_GRAY}
        strokeWidth={major ? 0.9 : 0.45}
      />
    );
  }

  const drawn = aspects
    .map((asp) => ({ asp, def: ASPECTS[asp.type], A: byId[asp.a], B: byId[asp.b] }))
    .filter((x) => x.def && x.A && x.B);

  const lines = drawn.filter((x) => x.def.line);
  const ellipses = drawn.filter((x) => x.asp.type === 'conjunction' && x.asp.orb <= CONJUNCTION_ELLIPSE_ORB);

  return (
    <div className="hc-root">
      <svg
        className="hc-svg"
        viewBox={`0 0 ${VIEW} ${VIEW}`}
        preserveAspectRatio="xMidYMid meet"
        role="img"
        aria-label={t('chartImageLabel')}
      >
        <g strokeLinecap="butt">
          {houses.map((lon, i) => {
            const n = i + 1;
            const axisColor = AXIS_COLOR_BY_HOUSE[n];
            const a = P(lon, R_CIRCLE_OUT);
            const b = P(lon, R_OUT + (axisColor ? 34 : 18));
            return (
              <line
                key={n}
                x1={a.x} y1={a.y} x2={b.x} y2={b.y}
                stroke={axisColor || GRAY_LINE}
                strokeWidth={axisColor ? 2.2 : 1.1}
              />
            );
          })}
        </g>

        {SIGN_NAMES.map((name, i) => (
          <path
            key={name}
            d={sectorPath(P, i * 30, (i + 1) * 30, R_OUT, R_IN)}
            fill={ELEMENT_COLORS[i % 4]}
          />
        ))}
        <g stroke="#ffffff" strokeWidth="3">
          {SIGN_NAMES.map((name, i) => {
            const a = P(i * 30, R_IN - 1);
            const b = P(i * 30, R_OUT + 1);
            return <line key={name} x1={a.x} y1={a.y} x2={b.x} y2={b.y} />;
          })}
        </g>

        {SIGN_NAMES.map((name, i) => {
          const p = P(i * 30 + 15, (R_OUT + R_IN) / 2);
          return <Glyph key={name} name={name} x={p.x} y={p.y} size={22} color="#ffffff" stroke={1.7} />;
        })}

        <g fill="none" stroke={CIRCLE_GRAY} strokeWidth="1.2">
          <circle cx={CX} cy={CY} r={R_CIRCLE_OUT} />
          <circle cx={CX} cy={CY} r={R_CIRCLE_IN} />
        </g>
        <g>{ticks}</g>

        <g fill="none" strokeLinecap="round">
          {lines.map(({ asp, def, A, B }, i) => {
            const p1 = P(A.lon, R_ASPECT);
            const p2 = P(B.lon, R_ASPECT);
            return (
              <line
                key={`${asp.a}-${asp.b}-${i}`}
                x1={p1.x} y1={p1.y} x2={p2.x} y2={p2.y}
                stroke={def.color}
                strokeWidth={1.1}
              />
            );
          })}
        </g>

        <g>
          {lines
            .filter((x) => x.def.symbol && hasGlyph(x.asp.type, 'aspect'))
            .map(({ asp, def, A, B }, i) => {
              const p1 = P(A.lon, R_ASPECT);
              const p2 = P(B.lon, R_ASPECT);
              const mx = (p1.x + p2.x) / 2;
              const my = (p1.y + p2.y) / 2;
              return (
                <g key={`s-${asp.a}-${asp.b}-${i}`}>
                  <rect x={mx - 7.5} y={my - 7.5} width={15} height={15} fill="#ffffff" />
                  <Glyph kind="aspect" name={asp.type} x={mx} y={my} size={13} color={def.color} stroke={1.3} />
                </g>
              );
            })}
        </g>

        <g fill="none" stroke={ELLIPSE_COLOR} strokeWidth="1.8">
          {ellipses.map(({ asp, A, B }, i) => {
            const p1 = P(A.lon, R_CIRCLE_OUT);
            const p2 = P(B.lon, R_CIRCLE_OUT);
            const mx = (p1.x + p2.x) / 2;
            const my = (p1.y + p2.y) / 2;
            const len = Math.hypot(p2.x - p1.x, p2.y - p1.y);
            const ang = (Math.atan2(p2.y - p1.y, p2.x - p1.x) * 180) / Math.PI;
            return (
              <ellipse
                key={`e-${asp.a}-${asp.b}-${i}`}
                cx={mx} cy={my} rx={len / 2 + 8} ry={8}
                transform={`rotate(${ang} ${mx} ${my})`}
              />
            );
          })}
        </g>

        <g>
          {items.map((b) => {
            const dot = P(b.lon, R_CIRCLE_OUT);
            const g = P(b.lon, PLANET_LEVELS[b.level]);
            const deg = degInSign(b.lon);
            const half = PLANET_GLYPH_SIZE / 2;
            const left = g.x < CX - 20;
            const tx = left ? g.x - half - 1 : g.x + half + 1;
            const ta = left ? 'end' : 'start';

            return (
              <g key={b.id}>
                <circle cx={dot.x} cy={dot.y} r={3.6} fill="#a39d3a" stroke="#5b4a3a" strokeWidth="0.7" />

                {hasGlyph(b.id) ? (
                  <Glyph name={b.id} x={g.x} y={g.y} size={PLANET_GLYPH_SIZE} color={BODY_COLORS[b.id] ?? PLANET_COLOR} stroke={1.9} />
                ) : (
                  <circle cx={g.x} cy={g.y} r={5} fill={INK} />
                )}

                <text x={tx} y={g.y - 7} textAnchor={ta} dominantBaseline="central" className="hc-text" fontSize={15}>
                  {deg}
                </text>
                {b.retrograde && (
                  <text x={tx} y={g.y + 8} textAnchor={ta} dominantBaseline="central" className="hc-text" fontSize={13}>
                    R
                  </text>
                )}
              </g>
            );
          })}
        </g>

        <g>
          {houses.map((lon, i) => {
            const n = i + 1;
            const axis = AXIS_BY_HOUSE[n];
            const p = P(lon, R_OUT + 30);
            let anchor = anchorFor(p.x);
            let y = p.y;
            if (n === 1) { anchor = 'end'; y += 17; }
            if (n === 7) { anchor = 'start'; y -= 17; }
            if (n === 10 || n === 4) anchor = 'end';
            return (
              <HouseLabel key={n} x={p.x} y={y} anchor={anchor} main={axis || ROMAN[i]} sup={degInSign(lon)} />
            );
          })}
        </g>
      </svg>

      <DegreeScale bodies={items} />
    </div>
  );
}
