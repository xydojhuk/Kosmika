import { useEffect, useLayoutEffect, useMemo, useRef, useState, type PointerEvent } from 'react';
import { createPortal } from 'react-dom';
import { useLanguage } from '../../hooks/useLanguage';
import type { ChartAspect, ChartBody } from '../../types/chart';
import { ASPECTS, R_ASPECT, R_CIRCLE_OUT } from './constants';
import { Glyph, hasGlyph } from './glyphs/Glyph';
import type { Point, Projector } from './lib/geometry';

interface Props {
  aspects: ChartAspect[];
  bodies: ChartBody[];
  project: Projector;
}

type Segment = { x1: number; y1: number; x2: number; y2: number };

function distanceSquared({ x, y }: Point, { x1, y1, x2, y2 }: Segment) {
  const dx = x2 - x1;
  const dy = y2 - y1;
  const lengthSquared = dx * dx + dy * dy;
  const fraction = lengthSquared ? ((x - x1) * dx + (y - y1) * dy) / lengthSquared : 0;
  const t = Math.max(0, Math.min(1, fraction));
  return (x - x1 - t * dx) ** 2 + (y - y1 - t * dy) ** 2;
}

function formatOrb(orb: number) {
  const seconds = Math.round(Math.abs(orb) * 3600);
  const pad = (n: number) => String(n).padStart(2, '0');
  return `${Math.floor(seconds / 3600)}°${pad(Math.floor(seconds / 60) % 60)}′${pad(seconds % 60)}″`;
}

function AspectTooltip({ aspect, x, y }: Point & { aspect: ChartAspect }) {
  const { t, aspectName, bodyName } = useLanguage();
  const ref = useRef<HTMLDivElement>(null);
  const phase = aspect.exact ? t('aspectExact') : aspect.applying ? t('aspectApplying')
    : aspect.separating ? t('aspectSeparating') : '';

  useLayoutEffect(() => {
    const el = ref.current;
    if (!el) return;
    const position = (cursor: number, size: number, limit: number) =>
      Math.max(8, cursor + size + 22 <= limit ? cursor + 14 : cursor - size - 14);
    el.style.left = `${position(x, el.offsetWidth, window.innerWidth)}px`;
    el.style.top = `${position(y, el.offsetHeight, window.innerHeight)}px`;
  });

  return createPortal(
    <div className="hc-aspect-tooltip" role="tooltip" ref={ref}>
      <strong>{aspectName(aspect.type)} ({ASPECTS[aspect.type].angle}°)</strong>
      {' · '}{bodyName(aspect.a)} ↔ {bodyName(aspect.b)}
      <div className="hc-aspect-tooltip__detail">
        {t('aspectOrb')} {formatOrb(aspect.orb)}{phase && ` · ${phase}`}
      </div>
    </div>,
    document.body,
  );
}

export default function AspectLines({ aspects, bodies, project }: Props) {
  const lines = useMemo(() => {
    const byId = new Map(bodies.map(body => [body.id, body]));
    return aspects.flatMap(aspect => {
      const def = ASPECTS[aspect.type];
      const a = byId.get(aspect.a);
      const b = byId.get(aspect.b);
      if (!def || !a || !b) return [];
      const radius = def.line ? R_ASPECT : R_CIRCLE_OUT;
      const { x: x1, y: y1 } = project(a.lon, radius);
      const { x: x2, y: y2 } = project(b.lon, radius);
      const segment = { x1, y1, x2, y2 };
      const key = `${aspect.a}-${aspect.b}-${aspect.type}`;
      const symbol = (color: string) => def.symbol && hasGlyph(aspect.type, 'aspect') && (
        <g key={key} transform={`translate(${(x1 + x2) / 2} ${(y1 + y2) / 2})`}>
          <rect x={-7.5} y={-7.5} width={15} height={15} fill="#fff" />
          <Glyph kind="aspect" name={aspect.type} x={0} y={0} size={13} color={color} stroke={1.3} />
        </g>
      );
      return [{ aspect, def, key, segment, symbol }];
    });
  }, [aspects, bodies, project]);

  const [active, setActive] = useState<typeof lines[number] | null>(null);
  const [cursor, setCursor] = useState<Point>({ x: 0, y: 0 });
  const clear = () => setActive(null);
  useEffect(() => {
    clear();
    window.addEventListener('scroll', clear, true);
    window.addEventListener('blur', clear);
    window.addEventListener('resize', clear);
    return () => {
      window.removeEventListener('scroll', clear, true);
      window.removeEventListener('blur', clear);
      window.removeEventListener('resize', clear);
    };
  }, [lines]);

  function hover(event: PointerEvent<SVGGElement>) {
    const matrix = event.currentTarget.getScreenCTM();
    if (!matrix || event.pointerType === 'touch') return;
    const point = new DOMPoint(event.clientX, event.clientY).matrixTransform(matrix.inverse());
    let best = Infinity;
    let nearest = null;
    for (const line of lines) {
      const distance = distanceSquared(point, line.segment);
      if (distance < best) {
        best = distance;
        nearest = line;
      }
    }
    setActive(nearest);
    setCursor({ x: event.clientX, y: event.clientY });
  }

  const drawing = useMemo(() => (
    <g pointerEvents="none">
      {lines.map(({ key, segment, def }) => def.line && (
        <line key={key} {...segment} stroke={def.color} strokeWidth={1.1} />
      ))}
      {lines.map(line => line.symbol(line.def.color))}
    </g>
  ), [lines]);

  const highlight = '#2864d7';
  return (
    <g fill="none" strokeLinecap="round">
      {drawing}
      {active && (
        <g pointerEvents="none">
          <line {...active.segment} stroke={highlight} strokeWidth={2.5} vectorEffect="non-scaling-stroke" />
          <circle cx={active.segment.x1} cy={active.segment.y1} r={5} stroke={highlight} strokeWidth={2} />
          <circle cx={active.segment.x2} cy={active.segment.y2} r={5} stroke={highlight} strokeWidth={2} />
          {active.symbol(highlight)}
          <AspectTooltip aspect={active.aspect} {...cursor} />
        </g>
      )}
      <g onPointerMove={hover} onPointerLeave={clear} onPointerCancel={clear}>
        {lines.map(({ key, segment }) => <line key={key} {...segment} className="hc-aspect-hit" />)}
      </g>
    </g>
  );
}
