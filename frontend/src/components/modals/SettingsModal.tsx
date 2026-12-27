import Modal from '../ui/Modal';
import { Icon } from '../ui/Icon';
import { useLanguage } from '../../hooks/useLanguage';
import { eventLayouts, useSettings, type EventLayout } from '../../hooks/useSettings';
import type { TranslationKey } from '../../locales';
import type { ChartEvent } from '../../types/chart';
import { EventSummary } from '../layout/RightPanel/ChartEvents';
import UpdateSettings from './UpdateSettings';
import './SettingsModal.css';

const layoutLabels: Record<EventLayout, TranslationKey> = {
  standard: 'eventLayoutStandard',
  'date-last': 'eventLayoutDateLast',
  'date-first': 'eventLayoutDateFirst',
};

const previewEvent: ChartEvent = {
  type: 'ingress', a: 'saturn', b: '', fromSign: 11, toSign: 0,
  localTime: '2026-02-14 02:10:00', offsetSeconds: -1, longitude: 0, orb: 7 + 56 / 60,
};

function HorarySettings() {
  const { t } = useLanguage();
  const { horaryEventLayout, setHoraryEventLayout } = useSettings();

  return (
    <section className="setting horary-settings" aria-label={t('horaryChart')}>
      <span className="setting__icon"><Icon name="chart" /></span>
      <div className="setting__text">
        <div className="setting__title">{t('horaryChart')}</div>
        <fieldset className="event-layout">
          <legend>{t('eventDisplay')}</legend>
          {eventLayouts.map(layout => (
            <label key={layout} className="event-layout__option">
              <input
                type="radio"
                name="horaryEventLayout"
                value={layout}
                checked={horaryEventLayout === layout}
                onChange={() => setHoraryEventLayout(layout)}
              />
              {t(layoutLabels[layout])}
              <EventSummary event={previewEvent} layout={layout} />
            </label>
          ))}
        </fieldset>
      </div>
    </section>
  );
}

export default function SettingsModal({ onClose }: { onClose: () => void }) {
  const { language, setLanguage, t } = useLanguage();

  return (
    <Modal title={t('settings')} onClose={onClose}>
      <div className="setting">
        <span className="setting__icon"><Icon name="globe" /></span>
        <div className="setting__text">
          <div className="setting__title">{t('language')}</div>
          <div className="setting__hint">{t('interfaceLanguage')}</div>
        </div>
        <label className="setting__value">
          <span className="visually-hidden">{t('interfaceLanguage')}</span>
          <select
            autoFocus
            value={language}
            onChange={(event) => setLanguage(event.target.value as 'en' | 'ru')}
          >
            <option value="en">{t('english')}</option>
            <option value="ru">{t('russian')}</option>
          </select>
          <Icon name="chevronDown" size={13} />
        </label>
      </div>
      <HorarySettings />
      <UpdateSettings />
    </Modal>
  );
}
