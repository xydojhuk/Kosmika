import type { ReactNode } from 'react';
import { ICON_PATHS, ICON_SCALE } from './iconPaths';

const ring = (cx: number, cy: number, r: number): string =>
  `M ${cx + r} ${cy} a ${r} ${r} 0 1 1 ${-2 * r} 0 a ${r} ${r} 0 1 1 ${2 * r} 0`;

const GLYPHS: Record<string, ReactNode> = {
  aries: (
    <>
      <path d="M12 21 V10" />
      <path d="M12 10 C12 5 8.5 3.2 6.2 4.8 C4 6.4 4.6 10 7.4 10.6" />
      <path d="M12 10 C12 5 15.5 3.2 17.8 4.8 C20 6.4 19.4 10 16.6 10.6" />
    </>
  ),
  taurus: (
    <>
      <path d={ring(12, 15, 5.5)} />
      <path d="M4.5 3.5 C4.5 9 8 10 12 10 C16 10 19.5 9 19.5 3.5" />
    </>
  ),
  gemini: (
    <>
      <path d="M4.5 4 C8 6.2 16 6.2 19.5 4" />
      <path d="M4.5 20 C8 17.8 16 17.8 19.5 20" />
      <path d="M9 5.5 V18.5" />
      <path d="M15 5.5 V18.5" />
    </>
  ),
  cancer: (
    <>
      <path d={ring(7.2, 9.6, 2.6)} />
      <path d="M9.6 8.4 C11.5 6 16.5 5.6 20 8.8" />
      <g transform="rotate(180 12 12)">
        <path d={ring(7.2, 9.6, 2.6)} />
        <path d="M9.6 8.4 C11.5 6 16.5 5.6 20 8.8" />
      </g>
    </>
  ),
  leo: (
    <>
      <path d={ring(7.6, 15, 3.2)} />
      <path d="M10.6 13.6 C10.2 7.5 12.2 4.4 15.2 4.4 C18.2 4.4 19 8 17.4 11.2 C16.2 13.8 16 17.2 17.4 19.2 C18.4 20.6 20.2 20.4 20.8 19" />
    </>
  ),
  virgo: (
    <>
      <path d="M3.5 6 C5.8 6 6.4 7 6.4 9 V18" />
      <path d="M6.4 9 C6.4 6.6 8 5.6 9.6 5.6 C11.2 5.6 12.3 6.6 12.3 9 V18" />
      <path d="M12.3 9 C12.3 6.6 13.9 5.6 15.5 5.6 C17.4 5.6 18.2 7 18.2 9.4 V15 C18.2 18.5 15.6 20.5 13.8 19.2 C12.2 18 13.2 15.6 16.6 15.8 C19 16 20.6 17.4 21 19" />
    </>
  ),
  libra: (
    <>
      <path d="M3.5 19 H20.5" />
      <path d="M3.5 14.6 H8.6 C5.8 13 6 6.8 12 6.8 C18 6.8 18.2 13 15.4 14.6 H20.5" />
    </>
  ),
  scorpio: (
    <>
      <path d="M3 6 C5.3 6 5.9 7 5.9 9 V17.5" />
      <path d="M5.9 9 C5.9 6.6 7.5 5.6 9.1 5.6 C10.7 5.6 11.8 6.6 11.8 9 V17.5" />
      <path d="M11.8 9 C11.8 6.6 13.4 5.6 15 5.6 C16.6 5.6 17.7 6.6 17.7 9 V16.5 C17.7 19.6 19.8 20.2 21.6 17.8" />
      <path d="M21.6 17.8 L21.6 14.6 M21.6 17.8 L18.8 17.4" />
    </>
  ),
  sagittarius: (
    <>
      <path d="M4.5 19.5 L19.5 4.5" />
      <path d="M10 4.5 H19.5 V14" />
      <path d="M7 12.5 L11.5 17" />
    </>
  ),
  capricorn: (
    <>
      <path d="M3.5 6.2 C5.6 6.2 6.6 7.4 7.2 9.4 L10.2 17.4 L12.6 7.6 C13.2 5.2 15.8 4.6 17.4 6.2 C19 7.8 18.4 10.6 16.8 12.6 C15.2 14.6 15.2 18.6 18 19 C20.8 19.4 21.4 15.6 18.6 15" />
    </>
  ),
  aquarius: (
    <>
      <path d="M3 9 L7.5 5.5 L12 9 L16.5 5.5 L21 9" />
      <path d="M3 18 L7.5 14.5 L12 18 L16.5 14.5 L21 18" />
    </>
  ),
  pisces: (
    <>
      <path d="M5 3 C10.2 7 10.2 17 5 21" />
      <path d="M19 3 C13.8 7 13.8 17 19 21" />
      <path d="M4 12 H20" />
    </>
  ),

  part_of_spirit: (
    <>
      <path d={ring(12, 12, 8.8)} />
      <path d="M12 3.2 V20.8" />
      <path d="M12 8.2 C9.6 8.2 8.4 9.8 8.4 12" />
    </>
  ),
};


const ASPECT_GLYPHS: Record<string, ReactNode> = {
  conjunction: (
    <>
      <path d={ring(7.6, 16.4, 2.8)} />
      <path d="M9.6 14.4 L18.4 5.6" />
    </>
  ),
  opposition: (
    <>
      <path d={ring(6.8, 17.2, 2.8)} />
      <path d={ring(17.2, 6.8, 2.8)} />
      <path d="M8.8 15.2 L15.2 8.8" />
    </>
  ),
  sextile: (
    <>
      <path d="M12 3.6 V20.4" />
      <path d="M4.7 7.8 L19.3 16.2" />
      <path d="M4.7 16.2 L19.3 7.8" />
    </>
  ),
  square: <path d="M5.5 5.5 H18.5 V18.5 H5.5 Z" />,
  trine: <path d="M12 4.5 L20 18.5 H4 Z" />,
  quincunx: (
    <>
      <path d="M12 4 V13.5" />
      <path d="M5.5 20 L12 13.5 L18.5 20" />
    </>
  ),
};

interface GlyphProps {
  name: string;
  x: number;
  y: number;
  size: number;
  color?: string;
  stroke?: number;
  kind?: 'body' | 'aspect';
}

export function Glyph({ name, x, y, size, color = 'currentColor', stroke = 1.7, kind = 'body' }: GlyphProps) {
  if (kind === 'body' && ICON_PATHS[name]) {
    const k = (size * (ICON_SCALE[name] ?? 1)) / 100;
    return (
      <path
        d={ICON_PATHS[name]}
        fill={color}
        fillRule="evenodd"
        transform={`translate(${x - 50 * k} ${y - 50 * k}) scale(${k})`}
      />
    );
  }

  const set = kind === 'aspect' ? ASPECT_GLYPHS : GLYPHS;
  const content = set[name];
  if (!content) return null;
  const k = size / 24;
  return (
    <g
      transform={`translate(${x - size / 2} ${y - size / 2}) scale(${k})`}
      color={color}
      fill="none"
      stroke={color}
      strokeWidth={stroke / k}
      strokeLinecap="round"
      strokeLinejoin="round"
    >
      {content}
    </g>
  );
}

export const hasGlyph = (name: string, kind: 'body' | 'aspect' = 'body'): boolean =>
  kind === 'aspect' ? Boolean(ASPECT_GLYPHS[name]) : Boolean(ICON_PATHS[name] || GLYPHS[name]);
