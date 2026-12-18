import { useRef } from 'react';
import type { ReactNode, RefObject } from 'react';
import { Icon } from './Icon';
import { useClickOutside } from '../../hooks/useClickOutside';
import { useLanguage } from '../../hooks/useLanguage';
import './IconButton.css';
import './Modal.css';

export default function Modal({ title, onClose, children }: { title: string; onClose: () => void; children: ReactNode }) {
  const { t } = useLanguage();
  const ref = useRef<HTMLDivElement>(null);
  useClickOutside(ref as RefObject<HTMLElement>, onClose);
  return (
    <div className="overlay">
      <div className="modal" ref={ref} role="dialog" aria-modal="true" aria-label={title}>
        <header className="modal__head">
          <h2>{title}</h2>
          <button type="button" className="icon-btn" onClick={onClose} aria-label={t('close')}>
            <Icon name="close" />
          </button>
        </header>
        <div className="modal__body">{children}</div>
      </div>
    </div>
  );
}
