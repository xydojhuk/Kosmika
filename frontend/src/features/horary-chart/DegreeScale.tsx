import { useMemo } from 'react';
import type { ReactNode } from 'react';
import type { ChartBody } from '../../types/chart';
import {
  SCALE_VIEW_W,
  SCALE_VIEW_H,
  SCALE_X_LEFT,
  SCALE_X_RIGHT,
  SCALE_AXIS_Y,
  SCALE_TOP_GLYPH_Y,
  SCALE_TOP_SIGN_Y,
  SCALE_TOP_RETRO_Y,
  SCALE_BOT_GLYPH_Y,
  SCALE_BOT_SIGN_Y,
  SCALE_BOT_RETRO_Y,
  SCALE_GLYPH_SIZE,
  SCALE_SIGN_SIZE,
  SCALE_MIN_GAP_X,
  RETRO_ARROW_COLOR,
  SCALE_TOP_KINDS,
  SCALE_BOTTOM_KINDS,
  SCALE_INCLUDED_IDS,
  PLANET_COLOR,
  BODY_COLORS,
  ELEMENT_COLORS,
  SIGN_NAMES,
} from './constants';
import { norm } from './lib/geometry';
import { Glyph, hasGlyph } from './glyphs/Glyph';
import './DegreeScale.css';
import { useLanguage } from '../../hooks/useLanguage';

interface DegreeScaleProps {
  bodies: ChartBody[];
}

interface PlacedScaleBody {
  body: ChartBody;
  degPos: number;
  x: number;
  signIndex: number;
  signName: string | undefined;
  signColor: string;
  row: 'top' | 'bottom';
}

function getDegInSign(body: ChartBody): number {
  if (typeof body.signDeg === 'number') {
    const mins = typeof body.signMin === 'number' ? body.signMin : 0;
    return Math.min(29.999, Math.max(0, body.signDeg + mins / 60));
  }
  return norm(body.lon) % 30;
}

function getSignIndex(body: ChartBody): number {
  if (typeof body.sign === 'number' && body.sign >= 0 && body.sign < 12) {
    return body.sign;
  }
  return Math.floor(norm(body.lon) / 30) % 12;
}

function degToX(deg: number): number {
  const ratio = Math.min(30, Math.max(0, deg)) / 30;
  return SCALE_X_LEFT + ratio * (SCALE_X_RIGHT - SCALE_X_LEFT);
}

function layoutRow(list: ChartBody[], row: 'top' | 'bottom'): PlacedScaleBody[] {
  const sorted = [...list]
    .map((body) => ({ body, degPos: getDegInSign(body), signIndex: getSignIndex(body) }))
    .sort((a, b) => a.degPos - b.degPos);

  let prevX = -Infinity;

  return sorted.map(({ body, degPos, signIndex }) => {
    const idealX = degToX(degPos);
    const x = Math.max(idealX, prevX + SCALE_MIN_GAP_X);
    prevX = x;

    const signName = SIGN_NAMES[signIndex];
    const signColor = ELEMENT_COLORS[signIndex % 4] ?? '#333333';

    return {
      body,
      degPos,
      x,
      signIndex,
      signName,
      signColor,
      row,
    };
  });
}

export default function DegreeScale({ bodies }: DegreeScaleProps) {
  const { t } = useLanguage();
  const placed = useMemo(() => {
    const filtered = bodies.filter((b) => SCALE_INCLUDED_IDS.includes(b.id));
    const topBodies = filtered.filter((b) => SCALE_TOP_KINDS.includes(b.kind));
    const botBodies = filtered.filter((b) => SCALE_BOTTOM_KINDS.includes(b.kind));

    return [
      ...layoutRow(topBodies, 'top'),
      ...layoutRow(botBodies, 'bottom'),
    ];
  }, [bodies]);

  const ticks: ReactNode[] = [];
  for (let d = 0; d <= 30; d++) {
    const x = degToX(d);
    const isMajor = d % 5 === 0;
    const halfTick = isMajor ? 7 : 4;

    ticks.push(
      <line
        key={`tick-${d}`}
        x1={x}
        y1={SCALE_AXIS_Y - halfTick}
        x2={x}
        y2={SCALE_AXIS_Y + halfTick}
        stroke="#777777"
        strokeWidth={isMajor ? 1.4 : 1}
      />
    );

    if (isMajor) {
      ticks.push(
        <text
          key={`lbl-${d}`}
          x={x}
          y={SCALE_AXIS_Y + 20}
          textAnchor="middle"
          dominantBaseline="central"
          className="ds-label"
        >
          {d}
        </text>
      );
    }
  }

  return (
    <div className="ds-root">
      <svg
        className="ds-svg"
        viewBox={`0 0 ${SCALE_VIEW_W} ${SCALE_VIEW_H}`}
        preserveAspectRatio="xMidYMid meet"
        role="img"
        aria-label={t('degreeScaleLabel')}
      >
        <line
          x1={SCALE_X_LEFT}
          y1={SCALE_AXIS_Y}
          x2={SCALE_X_RIGHT}
          y2={SCALE_AXIS_Y}
          stroke="#777777"
          strokeWidth={1.4}
        />

        <g>{ticks}</g>

        <g>
          {placed.map((item) => {
            const { body, x, signName, signColor, row } = item;
            const glyphY = row === 'top' ? SCALE_TOP_GLYPH_Y : SCALE_BOT_GLYPH_Y;
            const signY = row === 'top' ? SCALE_TOP_SIGN_Y : SCALE_BOT_SIGN_Y;
            const retroY = row === 'top' ? SCALE_TOP_RETRO_Y : SCALE_BOT_RETRO_Y;
            const bodyColor = BODY_COLORS[body.id] ?? PLANET_COLOR;

            return (
              <g key={`${row}-${body.id}`}>
                {body.retrograde && (
                  <text
                    x={x}
                    y={retroY}
                    textAnchor="middle"
                    dominantBaseline="central"
                    className="ds-retro"
                    fill={RETRO_ARROW_COLOR}
                  >
                    ←
                  </text>
                )}

                {hasGlyph(body.id) && (
                  <Glyph
                    name={body.id}
                    x={x}
                    y={glyphY}
                    size={SCALE_GLYPH_SIZE}
                    color={bodyColor}
                    stroke={1.9}
                  />
                )}

                {signName && hasGlyph(signName) && (
                  <Glyph
                    name={signName}
                    x={x}
                    y={signY}
                    size={SCALE_SIGN_SIZE}
                    color={signColor}
                    stroke={2}
                  />
                )}
              </g>
            );
          })}
        </g>
      </svg>
    </div>
  );
}
