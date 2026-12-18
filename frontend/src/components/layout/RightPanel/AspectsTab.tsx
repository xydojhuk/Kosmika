import Spoiler from '../../ui/Spoiler';
import BodyGlyph from '../../ui/BodyGlyph';
import type { ChartData } from '../../../types/chart';
import { useLanguage } from '../../../hooks/useLanguage';
import './DataTable.css';

export default function AspectsTab({ data }: { data: ChartData }) {
  const list = data.chartAspects ?? data.aspects ?? [];
  const { aspectName, t } = useLanguage();
  return (
    <Spoiler title={t('chartAspects')} defaultOpen badge={String(list.length)}>
      <table className="table">
        <tbody>
          {list.map((a, i) => (
            <tr key={i}>
              <td className="table__glyph">
                <BodyGlyph name={a.a} size={16} />
              </td>

              <td className="table__glyph">
                <BodyGlyph name={a.type} kind="aspect" size={16} />
              </td>

              <td className="table__glyph">
                <BodyGlyph name={a.b} size={16} />
              </td>

              <td className="table__name muted" title={aspectName(a.type)}>
                {aspectName(a.type)}
              </td>

              <td className="table__num">
                {a.orb.toFixed(2)}°
              </td>

              <td className="table__r">
                {a.exact ? '=' : a.applying ? 'A' : 'S'}
              </td>
            </tr>
          ))}
        </tbody>
      </table>
      <p className="legend">{t('aspectLegend')}</p>
    </Spoiler>
  );
}
