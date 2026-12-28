import { useId, useState } from 'react';
import BodyGlyph from '../../components/ui/BodyGlyph';
import { Icon } from '../../components/ui/Icon';
import { useLanguage } from '../../hooks/useLanguage';
import { hasGlyph } from '../horary-chart';

import { transitText } from './text';
import type { Entry } from './types';
import './TransitCard.css';

function Body({ id, name }: { id: string; name: string }) {
  const abbreviation = (id === 'asc' || id === 'mc') && !hasGlyph(id) ? id.toUpperCase() : null;
  return (
    <span className="transit-card__body">
      {abbreviation ? <b>{abbreviation}</b> : <BodyGlyph name={id} size={22} />}
      {name !== abbreviation && name}
    </span>
  );
}

export default function TransitCard({ entry, zone, now, onCopy }: {
  entry: Entry;
  zone: string;
  now: number;
  onCopy: () => void;
}) {
  const { language } = useLanguage();
  const [open, setOpen] = useState(false);
  const detailsId = useId();
  const { interval } = entry;
  const item = transitText(entry, zone, language, now);
  const { t, start, end, passes, selected, reading } = item;
  const exact = selected ? [selected] : passes;
  const toggle = open ? t.collapse : t.expand;

  return (
    <article className="transit-card" data-nature={item.nature} data-planet={interval.planet} data-natal={interval.natal.id}>
      <header className="transit-card__header">
        <div className="transit-card__subject">
          <div className="transit-card__title">
            <Body id={interval.planet} name={item.body} />
            <span className="transit-card__aspect">
              <BodyGlyph kind="aspect" name={interval.aspect} size={22} />
              {item.aspect}
            </span>
            <Body id={interval.natal.id} name={item.target} />
          </div>
          <div className="transit-card__meta">
            <span>{t[item.nature]} · {item.angle}</span>
            {selected && <span>{t.pass} {selected.number}</span>}
            <span>{item.dayStatus ?? selected?.status ?? item.status}</span>
          </div>
        </div>
        <dl className="transit-card__dates">
          <div>
            <dt>{t.start}</dt>
            <dd title={start.full}>{start.short}</dd>
          </div>
          <div>
            <dt>{t.exact}</dt>
            <dd className="transit-card__exact">
              {exact.length ? exact.map(pass => (
                <span key={pass.id} title={`${t.pass} ${pass.number} · ${pass.date.full} · ${pass.motion}`}>
                  {pass.date.short}
                </span>
              )) : t.none}
            </dd>
          </div>
          <div>
            <dt>{t.end}</dt>
            <dd title={end.full}>{end.short}</dd>
          </div>
        </dl>
        <div className="transit-card__actions">
          <button type="button" onClick={onCopy} title={t.copy} aria-label={t.copy}>
            <svg width="16" height="16" viewBox="0 0 16 16" fill="none" stroke="currentColor" strokeWidth="1.3" aria-hidden="true">
              <rect x="5.5" y="5.5" width="8" height="9" rx="1.5" />
              <path d="M3.5 10.5h-.4c-.9 0-1.6-.7-1.6-1.6V3.1c0-.9.7-1.6 1.6-1.6h4.8c.9 0 1.6.7 1.6 1.6v.4" />
            </svg>
          </button>
          <button type="button" onClick={() => setOpen(!open)} title={toggle} aria-label={toggle}
            aria-expanded={open} aria-controls={detailsId}>
            <Icon name="chevronDown" />
          </button>
        </div>
      </header>
      {open && (
        <div id={detailsId} className="transit-card__details">
          <div className="transit-card__zone"><Icon name="clock" /> {t.zone}: {zone}</div>
          <dl className="transit-card__fields">
            {item.fields.map(([label, value]) => (
              <div key={label}><dt>{label}</dt><dd>{value}</dd></div>
            ))}
          </dl>
          <h4>{t.passes}</h4>
          {passes.length ? (
            <ol className="transit-card__passes">
              {passes.map(pass => (
                <li key={pass.id} aria-current={pass.selected || undefined}>
                  <div>
                    <strong>{t.pass} {pass.number}</strong>
                    {pass.selected && <span> · {t.selected}</span>}
                    <div>{pass.date.full}</div>
                  </div>
                  <div><span>{t.longitude}</span><div>{pass.longitude}</div></div>
                  <div><span>{t.motion}</span><div>{pass.motion}</div></div>
                  <div><span>{t.status}</span><div>{pass.status}</div></div>
                </li>
              ))}
            </ol>
          ) : <p>{t.none}</p>}
          {item.series && <p className="transit-card__series">{t.series}</p>}
          {reading && (
            <section className="transit-card__reading">
              <h4>{t.reading}</h4>
              <p>{reading.short}</p>
              {reading.detailed && (
                <details>
                  <summary><Icon name="chevron" />{t.more}</summary>
                  <p>{reading.detailed}</p>
                </details>
              )}
            </section>
          )}
        </div>
      )}
    </article>
  );
}
