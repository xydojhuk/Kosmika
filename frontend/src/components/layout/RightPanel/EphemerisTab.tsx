import Spoiler from '../../ui/Spoiler';
import BodyGlyph from '../../ui/BodyGlyph';
import type { ChartData } from '../../../types/chart';
import { SIGN_NAMES } from '../../../features/horary-chart';
import { useLanguage } from '../../../hooks/useLanguage';
import './DataTable.css';

export default function EphemerisTab({ data }: { data: ChartData }) {
  const list = data.bodies.filter((b) => b.id !== 'part_of_spirit');
  const { bodyName, signName, t } = useLanguage();
  return (
    <>
      <Spoiler title={t('positionsAtChartTime')} defaultOpen badge={String(list.length)}>
        <table className="table">
          <tbody>
            {list.map((b) => (
              <tr key={b.id}>
                <td className="table__glyph">
                  <BodyGlyph name={b.id} />
                </td>

                <td className="table__name">
                  {bodyName(b.id, b.name)}
                </td>

                <td className="table__num">
                  {b.signDeg}°{String(b.signMin).padStart(2, '0')}′
                </td>

                <td className="table__sign" title={signName(b.sign)}>
                  <BodyGlyph name={SIGN_NAMES[b.sign]} size={16} />
                </td>

                <td className="table__r">
                  {b.retrograde ? 'R' : ''}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </Spoiler>
    </>
  );
}
