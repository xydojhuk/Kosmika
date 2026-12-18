import { Glyph } from '../../features/horary-chart';
import './BodyGlyph.css';

export default function BodyGlyph({
  name,
  size = 18,
  kind = 'body',
}: {
  name: string;
  size?: number;
  kind?: 'body' | 'aspect';
}) {
  return (
    <svg className="glyph" width={size} height={size} viewBox="-14 -14 28 28" aria-hidden="true">
      <Glyph name={name} kind={kind} x={0} y={0} size={22} color="currentColor" stroke={1.7} />
    </svg>
  );
}
