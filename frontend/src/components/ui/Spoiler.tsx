import { useState } from 'react';
import type { ReactNode } from 'react';
import { Icon } from './Icon';
import './Spoiler.css';

export default function Spoiler({ title, children, defaultOpen = false, badge }: {
  title: string;
  children: ReactNode;
  defaultOpen?: boolean;
  badge?: string;
}) {
  const [open, setOpen] = useState(defaultOpen);
  return (
    <section className={'spoiler' + (open ? ' is-open' : '')}>
      <button type="button" className="spoiler__head" onClick={() => setOpen(!open)} aria-expanded={open}>
        <Icon name="chevron" size={14} className="spoiler__caret" />
        <span className="spoiler__title">{title}</span>
        {badge && <span className="badge">{badge}</span>}
      </button>
      {open && <div className="spoiler__body">{children}</div>}
    </section>
  );
}
