import './ComingSoon.css';
import { useLanguage } from '../../../hooks/useLanguage';

export default function ComingSoon() {
  const { t } = useLanguage();
  return (
    <div className="placeholder">
      <span className="placeholder__tag">{t('comingSoon')}</span>
    </div>
  );
}
