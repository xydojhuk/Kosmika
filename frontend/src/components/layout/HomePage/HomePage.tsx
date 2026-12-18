import { Icon } from '../../ui/Icon';
import type { SavedHoraryChart } from '../../../types/app';
import { formatDate, formatTime } from '../../../lib/format';
import { getChartCityName } from '../../../lib/city';
import { useLanguage } from '../../../hooks/useLanguage';

import './HomePage.css';

interface Props {
  charts: SavedHoraryChart[];
  onNewChart: () => void;
  onOpenChart: (id: string) => void;
}

export default function HomePage({
  charts,
  onNewChart,
  onOpenChart,
}: Props) {
  const latest = charts[0];
  const { language, t } = useLanguage();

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
              onClick={() => latest && onOpenChart(latest.id)}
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

          {charts.length === 0 ? (
            <div className="home__empty">
              <Icon name="folder" size={19} />
              <span>{t('noSavedCharts')}</span>
            </div>
          ) : (
            <div className="home__list">
              {charts.slice(0, 10).map((chart) => (
                <button
                  type="button"
                  className="home__item"
                  key={chart.id}
                  onClick={() => onOpenChart(chart.id)}
                >
                  <span className="home__item-icon">
                    <Icon name="file" />
                  </span>

                  <span className="home__item-info">
                    <strong>
                      {getChartCityName(chart.data.meta, language, chart.request.city)}
                    </strong>

                    <small>
                      {formatDate(chart.data.meta.localTime, language)}
                      {' · '}
                      {formatTime(chart.data.meta.localTime)}
                    </small>
                  </span>

                  <Icon
                    name="chevron"
                    className="home__item-arrow"
                  />
                </button>
              ))}
            </div>
          )}
        </section>
      </div>
    </main>
  );
}
