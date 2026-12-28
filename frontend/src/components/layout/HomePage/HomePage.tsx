import { Icon } from '../../ui/Icon';
import ChartListItem from '../../ui/ChartListItem';
import type { ChartListProps } from '../../../types/app';
import { useLanguage } from '../../../hooks/useLanguage';

import './HomePage.css';

interface Props extends ChartListProps {
  status: 'loading' | 'ready' | 'failed';
}

export default function HomePage({
  charts,
  onNewChart,
  status,
  ...actions
}: Props) {
  const latest = charts[0];
  const { t } = useLanguage();

  return (
    <main className="home">
      <div className="home__container">
        <div className="home__intro">
          <h1>{t('welcomeTitle')}</h1>
          <p>{t('welcomeText')}</p>

          <div className="home__actions">
            <button
              className="home__button home__button--primary"
              onClick={onNewChart}
              type="button"
            >
              <Icon name="plus" />
              {t('newHorary')}
            </button>

            <button
              className="home__button home__button--secondary"
              type="button"
              disabled={!latest}
              onClick={() => latest && actions.onOpenChart(latest.id)}
            >
              <Icon name="folder" />
              {t('openLast')}
            </button>
          </div>
        </div>

        <section className="home__recent">
          <div className="home__recent-header">
            <h2>{t('recentCharts')}</h2>
            <span>{charts.length}</span>
          </div>

          {status === 'loading' ? (
            <div className="home__empty" role="status">{t('chartsLoading')}</div>
          ) : charts.length === 0 && status === 'ready' ? (
            <div className="home__empty">
              <Icon name="folder" size={19} />
              <span>{t('noSavedCharts')}</span>
            </div>
          ) : (
            <div className="home__list">
              {charts.map(chart => (
                <ChartListItem key={chart.id} chart={chart} {...actions} />
              ))}
            </div>
          )}
        </section>
      </div>
    </main>
  );
}
