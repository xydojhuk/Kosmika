import Modal from '../ui/Modal';
import { Icon } from '../ui/Icon';
import { useLanguage } from '../../hooks/useLanguage';
import UpdateSettings from './UpdateSettings';
import './SettingsModal.css';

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
            value={language}
            onChange={(event) => setLanguage(event.target.value as 'en' | 'ru')}
          >
            <option value="en">{t('english')}</option>
            <option value="ru">{t('russian')}</option>
          </select>
          <Icon name="chevronDown" size={13} />
        </label>
      </div>
      <UpdateSettings />
    </Modal>
  );
}
