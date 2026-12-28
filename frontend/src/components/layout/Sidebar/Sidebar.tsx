import { Icon } from '../../ui/Icon';
import ChartListItem from '../../ui/ChartListItem';
import type { ChartListProps } from '../../../types/app';
import { useAppInfo } from '../../../hooks/useAppInfo';
import { useLanguage } from '../../../hooks/useLanguage';

import './Sidebar.css';

interface Props extends ChartListProps {
  activeChartId: string;
}

export default function Sidebar({
  charts,
  activeChartId,
  onNewChart,
  ...actions
}: Props) {
  const { t } = useLanguage();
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
            charts.map(chart => (
              <ChartListItem key={chart.id} chart={chart} active={activeChartId === chart.id} {...actions} />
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
