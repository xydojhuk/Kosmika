import { Icon } from '../../ui/Icon';
import type { SavedHoraryChart } from '../../../types/app';
import { formatDate, formatTime } from '../../../lib/format';
import { getChartCityName } from '../../../lib/city';
import { useAppInfo } from '../../../hooks/useAppInfo';
import { useLanguage } from '../../../hooks/useLanguage';

import './Sidebar.css';

interface Props {
  charts: SavedHoraryChart[];
  activeChartId: string;
  onNewChart: () => void;
  onSelectChart: (id: string) => void;
}

export default function Sidebar({
  charts,
  activeChartId,
  onNewChart,
  onSelectChart,
}: Props) {
  const { language, t } = useLanguage();
  const appInfo = useAppInfo();

  return (
    <aside className="sidebar">
      <div className="side-actions">
        <button
          type="button"
          className="side-action side-action--primary"
          onClick={onNewChart}
        >
          <Icon name="plus" />
          <span>{t('newHorary')}</span>
          <kbd>Ctrl N</kbd>
        </button>
      </div>

      <div className="side-scroll">
        <section className="side-section">
          <h3 className="side-title">
            {t('allCharts')}
            <span className="side-count">{charts.length}</span>
          </h3>

          {charts.length === 0 ? (
            <div className="side-empty">
              {t('noChartsYet')}
            </div>
          ) : (
            charts.map((item) => (
              <button
                type="button"
                key={item.id}
                className={
                  'side-item'
                  + (activeChartId === item.id ? ' is-active' : '')
                }
                onClick={() => onSelectChart(item.id)}
              >
                <span className="side-item__icon">
                  <Icon name="chart" />
                </span>

                <span className="side-item__text">
                  <span className="side-item__title">
                    {getChartCityName(item.data.meta, language, item.request.city)}
                  </span>

                  <span className="side-item__sub">
                    {formatDate(item.data.meta.localTime, language)}
                    {' · '}
                    {formatTime(item.data.meta.localTime)}
                  </span>
                </span>
              </button>
            ))
          )}
        </section>
      </div>

      <footer className="side-foot">
        {appInfo && (
          <h3 className="side-title">
            {appInfo.name} v{appInfo.version}
          </h3>
        )}
      </footer>
    </aside>
  );
}
