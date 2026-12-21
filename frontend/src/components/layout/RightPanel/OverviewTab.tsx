import Spoiler from '../../ui/Spoiler';
import ChartEvents from './ChartEvents';
import type { ChartData } from '../../../types/chart';
import { formatDate, formatTime } from '../../../lib/format';
import { getChartCityName } from '../../../lib/city';
import './OverviewTab.css';
import { useLanguage } from '../../../hooks/useLanguage';

export default function OverviewTab({ data, eventsFailed }: { data: ChartData; eventsFailed: boolean }) {
  const { meta } = data;
  const { language, t } = useLanguage();
  return (
    <>
      <Spoiler title={t('chartData')} defaultOpen>
        <dl className="props">
          <dt>{t('date')}</dt><dd>{formatDate(meta.localTime, language)}</dd>
          <dt>{t('time')}</dt><dd>{formatTime(meta.localTime)}</dd>
          <dt>{t('place')}</dt><dd>{getChartCityName(meta, language)}</dd>
          <dt>{t('houses')}</dt><dd>{meta.houseSystem ?? '—'}</dd>
          <dt>{t('sect')}</dt><dd>{data.sect === 'night' ? t('night') : data.sect === 'day' ? t('day') : '—'}</dd>
        </dl>
      </Spoiler>
      {data.events ? <ChartEvents events={data.events} /> : (
        <p role="status" className="chart-events__note chart-events__window">
          {t(eventsFailed ? 'eventsFailed' : 'calculating')}
        </p>
      )}
    </>
  );
}
