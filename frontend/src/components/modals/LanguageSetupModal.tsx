import Modal from '../ui/Modal';
import { useLanguage } from '../../hooks/useLanguage';
import type { Language } from '../../locales';
import './LanguageSetupModal.css';

export default function LanguageSetupModal({ onComplete }: { onComplete: () => void }) {
  const { language, setLanguage, t } = useLanguage();

  function finish() {
    setLanguage(language);
    onComplete();
  }

  const options: Array<{ value: Language; label: string }> = [
    { value: 'en', label: 'English' },
    { value: 'ru', label: 'Русский' },
  ];

  return (
    <Modal title={t('chooseLanguage')} onClose={finish}>
      <div className="language-setup">
        <p>{t('languageSetupHint')}</p>

        <div className="language-setup__options">
          {options.map((option) => (
            <button
              key={option.value}
              type="button"
              className={
                'language-setup__option'
                + (language === option.value ? ' is-selected' : '')
              }
              aria-pressed={language === option.value}
              onClick={() => setLanguage(option.value)}
            >
              {option.label}
            </button>
          ))}
        </div>

        <div className="language-setup__footer">
          <button type="button" className="language-setup__continue" onClick={finish}>
            {t('continue')}
          </button>
        </div>
      </div>
    </Modal>
  );
}
