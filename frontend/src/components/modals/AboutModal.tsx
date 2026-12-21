import { useState } from 'react';
import { Icon } from '../ui/Icon';
import Modal from '../ui/Modal';
import LicenseReader from './LicenseReader';
import { useAppInfo } from '../../hooks/useAppInfo';
import './AboutModal.css';
import { useLanguage } from '../../hooks/useLanguage';

export default function AboutModal({ onClose }: { onClose: () => void }) {
  const { t } = useLanguage();
  const appInfo = useAppInfo();
  const [reading, setReading] = useState(false);

  if (reading && appInfo) {
    return (
      <Modal title={t('licenses')} onClose={onClose}>
        <LicenseReader text={appInfo.licenses} onBack={() => setReading(false)} />
      </Modal>
    );
  }
  return (
    <Modal title={t('aboutProject')} onClose={onClose}>
      <section className="about-project">
        <div className="about-project__description">
          <h1>{appInfo?.name ?? ''}</h1>
          <p>
            {t('aboutDescription')}
          </p>
        </div>

        <div className="about-project__meta">
          <div className="about-project__meta-item">
            <span>{t('version')}</span>
            <strong>{appInfo?.version ?? ''}</strong>
          </div>

          <div className="about-project__meta-item">
            <span>{t('status')}</span>
            <strong>{t('releaseStatus')}</strong>
          </div>
        </div>

        <button type="button" className="about-project__licenses" disabled={!appInfo} onClick={() => setReading(true)}>
          <Icon name="book" />
          <span>{t('licenses')}</span>
          <Icon name="chevron" />
        </button>

        <div className="about-project__footer">
          <a
            href={appInfo?.githubUrl ?? '#'}
            target="_blank"
            rel="noopener noreferrer"
            className="about-project__github"
          >
            <svg viewBox="0 0 24 24" width="18" height="18" fill="currentColor">
              <path d="M12 .75a11.25 11.25 0 0 0-3.56 21.92c.56.1.77-.24.77-.54v-1.9c-3.13.68-3.79-1.33-3.79-1.33-.51-1.3-1.25-1.65-1.25-1.65-1.02-.7.08-.69.08-.69 1.13.08 1.73 1.16 1.73 1.16 1 1.72 2.62 1.22 3.26.93.1-.73.39-1.22.71-1.5-2.5-.28-5.13-1.25-5.13-5.56 0-1.23.44-2.24 1.16-3.03-.12-.28-.5-1.43.11-2.98 0 0 .95-.3 3.1 1.16a10.8 10.8 0 0 1 5.64 0c2.15-1.46 3.1-1.16 3.1-1.16.62 1.55.23 2.7.12 2.98.72.79 1.15 1.8 1.15 3.03 0 4.32-2.64 5.27-5.15 5.55.41.36.76 1.03.76 2.08v3.08c0 .3.2.65.77.54A11.25 11.25 0 0 0 12 .75Z" />
            </svg>

            <span>{t('openGitHub')}</span>

            <svg viewBox="0 0 16 16" width="14" height="14" fill="none">
              <path
                d="M5 3h8v8M13 3 6 10M11 9v3H3V4h3"
                stroke="currentColor"
                strokeWidth="1.4"
                strokeLinecap="round"
                strokeLinejoin="round"
              />
            </svg>
          </a>
        </div>
      </section>
    </Modal>
  );
}
