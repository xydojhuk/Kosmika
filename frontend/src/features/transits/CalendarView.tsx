import { memo, useCallback, useEffect, useLayoutEffect, useMemo, useRef, useState } from 'react';
import type { ReactNode } from 'react';
import { ClipboardSetText } from '../../../wailsjs/runtime/runtime';
import { Icon } from '../../components/ui/Icon';
import { useLanguage } from '../../hooks/useLanguage';
import TransitCard from './TransitCard';
import TransitFilters from './filters';
import { adjacentPeriod, defaultFilters, filterCount, groupDays, periodEntries, unfiltered, zonedDate } from './periods';
import type { Mode } from './periods';
import { copyText, transitBodyName } from './text';
import type { Calendar, Entry } from './types';
import './CalendarView.css';

const labels = {
  ru: {
    year: 'Год', month: 'Месяц', annual: 'Весь год', previous: 'Предыдущий период', next: 'Следующий период',
    today: 'Сегодня', orbs: 'Орбисы', filters: 'Фильтры', reset: 'Сбросить фильтры',
    all: 'Все за период', exact: 'Точные', active: 'Активные сейчас', mode: 'Режим отображения',
    inOrb: 'В орбисе', exactToday: 'Точный в этот день',
    exactHint: 'Точные прохождения и отдельно — другие аспекты в орбисе в эти дни',
    periodHint: 'Все интервалы действия, пересекающие выбранный период',
    copy: 'Копировать', format: 'Формат', brief: 'Краткий', detailed: 'Подробный',
    selection: 'Текущая выборка', wholeMonth: 'Весь месяц', unfiltered: 'Без фильтров · включая транзитную Луну',
    copied: 'Скопировано записей', error: 'Не удалось скопировать записи', nothing: 'Нет записей для копирования',
    empty: 'В этом периоде нет подходящих транзитов', emptyDay: 'На сегодня нет записей', more: 'Показать ещё',
  },
  en: {
    year: 'Year', month: 'Month', annual: 'Full year', previous: 'Previous period', next: 'Next period',
    today: 'Today', orbs: 'Orbs', filters: 'Filters', reset: 'Reset filters',
    all: 'All in period', exact: 'Exact', active: 'Active now', mode: 'Display mode',
    inOrb: 'In orb', exactToday: 'Exact on this day',
    exactHint: 'Exact passes, with other aspects in orb on those days shown separately',
    periodHint: 'All intervals active during any part of the selected period',
    copy: 'Copy', format: 'Format', brief: 'Brief', detailed: 'Detailed',
    selection: 'Current selection', wholeMonth: 'Full month', unfiltered: 'Unfiltered · including the transiting Moon',
    copied: 'Entries copied', error: 'Could not copy entries', nothing: 'No entries to copy',
    empty: 'No matching transits in this period', emptyDay: 'No entries for today', more: 'Show more',
  },
};

const years = Array.from({ length: 2099 - 1973 + 1 }, (_, i) => 1973 + i);
const daysPerPage = 14;
type Copy = (entries: Entry[], annual?: boolean) => void;

function Popover({ trigger, kind, disabled, children }: {
  trigger: ReactNode;
  kind: 'copy' | 'filters';
  disabled?: boolean;
  children: (close: () => void) => ReactNode;
}) {
  const [open, setOpen] = useState(false);
  const root = useRef<HTMLDivElement>(null);
  const button = useRef<HTMLButtonElement>(null);

  useEffect(() => {
    if (!open) return;
    function outside(event: Event) {
      if (!root.current?.contains(event.target as Node)) setOpen(false);
    }
    document.addEventListener('pointerdown', outside);
    document.addEventListener('focusin', outside);
    return () => {
      document.removeEventListener('pointerdown', outside);
      document.removeEventListener('focusin', outside);
    };
  }, [open]);

  function close() {
    setOpen(false);
    button.current?.focus();
  }

  return (
    <div ref={root} onKeyDown={event => {
      if (open && event.key === 'Escape') {
        event.stopPropagation();
        close();
      }
    }}>
      <button type="button" ref={button} className="tc-trigger" data-popover={kind} aria-expanded={open && !disabled}
        disabled={disabled} onClick={() => setOpen(!open)}>
        {trigger}<Icon name="chevronDown" size={14} />
      </button>
      {open && !disabled && <div className={`tc-popover tc-popover--${kind}`}>{children(close)}</div>}
    </div>
  );
}

const Card = memo(function Card({ entry, zone, now, onCopy }: {
  entry: Entry; zone: string; now: number; onCopy: Copy;
}) {
  return <TransitCard entry={entry} zone={zone} now={now} onCopy={() => onCopy([entry])} />;
}, (prev, next) => {
  if (prev.entry !== next.entry || prev.zone !== next.zone || prev.onCopy !== next.onCopy) return false;
  if (prev.now === next.now) return true;
  const { start, end, passes } = next.entry.interval;
  const crossed = (at?: number | null) => at != null && Math.sign(at - prev.now) !== Math.sign(at - next.now);
  return !crossed(start) && !crossed(end) && !passes?.some(pass => crossed(pass.at));
});

function OrbStrip({ entries, zone, now, onCopy }: {
  entries: Entry[]; zone: string; now: number; onCopy: Copy;
}) {
  const { language, aspectName } = useLanguage();
  const [selected, setSelected] = useState<string>();
  const expanded = entries.find(entry => entry.interval.id === selected);
  const t = labels[language];
  return (
    <>
      <div className="tc-orb-strip">
        <span>{t.inOrb}</span>
        {entries.map(({ interval, exactOnDay }) => (
          <button key={interval.id} type="button" aria-expanded={selected === interval.id}
            onClick={() => setSelected(selected === interval.id ? undefined : interval.id)}>
            {transitBodyName(language, interval.planet)} · {aspectName(interval.aspect)} · {transitBodyName(language, interval.natal.id)}
            {exactOnDay && <strong>{t.exactToday}</strong>}
            <Icon name="chevronDown" size={12} />
          </button>
        ))}
      </div>
      {expanded && <Card key={selected} entry={expanded} zone={zone} now={now} onCopy={onCopy} />}
    </>
  );
}

const CalendarList = memo(function CalendarList({ entries, zone, now, annual, monthNames, dateKey, current, jump, onJumped, onCopy, intervals, mode, from, until }: {
  entries: Entry[];
  intervals: Entry[];
  mode: Mode;
  from: number;
  until: number;
  zone: string;
  now: number;
  annual: boolean;
  monthNames: string[];
  dateKey: (at: number) => string;
  current: boolean;
  jump: boolean;
  onJumped: () => void;
  onCopy: Copy;
}) {
  const { language } = useLanguage();
  const t = labels[language];
  const list = useRef<HTMLDivElement>(null);
  const marker = useRef<HTMLDivElement>(null);
  const more = useRef<HTMLButtonElement>(null);
  const [limit, setLimit] = useState(daysPerPage);
  const today = dateKey(now);
  const days = useMemo(() => groupDays(entries, intervals, mode, from, until, dateKey, current ? today : undefined),
    [entries, intervals, mode, from, until, dateKey, current, today]);
  const formatDay = useMemo(() => new Intl.DateTimeFormat(language, {
    timeZone: zone, day: 'numeric', month: 'long', weekday: 'long',
  }).format, [language, zone]);

  useLayoutEffect(() => {
    if (!jump) return;
    const index = days.findIndex(item => item.key === today);
    if (index >= limit) {
      setLimit(index + daysPerPage);
      return;
    }
    if (list.current && marker.current) list.current.scrollTop = marker.current.offsetTop;
    onJumped();
  }, [jump, days, today, limit, entries.length, onJumped]);

  useEffect(() => {
    const target = more.current;
    if (!target || !window.IntersectionObserver) return;
    const observer = new IntersectionObserver(([entry]) => {
      if (entry.isIntersecting && list.current?.clientHeight) setLimit(limit + daysPerPage);
    }, { root: list.current, rootMargin: '400px 0px' });
    observer.observe(target);
    return () => observer.disconnect();
  }, [limit, days.length]);

  if (!entries.length) return <div className="tc-empty"><Icon name="calendar" size={26} />{t.empty}</div>;
  return (
    <div className="tc-list" ref={list}>
      {days.slice(0, limit).map(({ key, at, entries: items, additional }, i) => {
        const month = key.slice(5, 7);
        const isToday = key === today;
        return (
          <div key={key} ref={isToday ? marker : undefined} className="tc-day">
            {annual && month !== days[i - 1]?.key.slice(5, 7) && <h3>{monthNames[Number(month) - 1]}</h3>}
            <h4 aria-current={isToday ? 'date' : undefined}>
              <time dateTime={key}>{formatDay(at)}</time>
              {isToday && <strong>{t.today}</strong>}
              <span>{items.length + (mode === 'all' ? additional.length : 0)}</span>
            </h4>
            {!items.length && !additional.length && <div className="tc-empty-day">{t.emptyDay}</div>}
            {items.map(entry => (
              <Card key={`${entry.interval.id}:${entry.pass?.id ?? ''}`} entry={entry} zone={zone} now={now} onCopy={onCopy} />
            ))}
            {additional.length > 0 && <OrbStrip entries={additional} zone={zone} now={now} onCopy={onCopy} />}
          </div>
        );
      })}
      {limit < days.length && (
        <button type="button" className="tc-more" ref={more} onClick={() => setLimit(limit + daysPerPage)}>
          {t.more}<Icon name="chevronDown" />
        </button>
      )}
    </div>
  );
});

export default function CalendarView({ calendar, zone, year, month, onPeriod, onOrbs, profiles, placeholder }: {
  calendar: Calendar | null;
  zone: string;
  year: number;
  month: number;
  onPeriod: (year: number, month: number) => void;
  onOrbs: () => void;
  profiles: ReactNode;
  placeholder: ReactNode;
}) {
  const { language } = useLanguage();
  const t = labels[language];
  const [now, setNow] = useState(Date.now);
  const [mode, setMode] = useState<Mode>('all');
  const [filters, setFilters] = useState(defaultFilters);
  const [detailed, setDetailed] = useState(false);
  const [jump, setJump] = useState(false);
  const [toast, setToast] = useState<{ text: string; error: boolean } | null>(null);
  const dateKey = useMemo(() => zonedDate(zone || 'UTC'), [zone]);
  const [currentYear, currentMonth] = dateKey(now).split('-').map(Number);
  const [copyMonth, setCopyMonth] = useState(month || (year === currentYear ? currentMonth : 1));
  const monthNames = useMemo(() => {
    const format = new Intl.DateTimeFormat(language, { timeZone: 'UTC', month: 'long' }).format;
    return Array.from({ length: 12 }, (_, i) => {
      const name = format(Date.UTC(2000, i, 1));
      return name[0].toUpperCase() + name.slice(1);
    });
  }, [language]);
  const activeAt = mode === 'active' ? now : 0;
  const periods = useMemo(() => calendar ? Array.from({ length: 13 }, (_, i) =>
    periodEntries(calendar, i, mode, filters, activeAt)) : [], [calendar, mode, filters, activeAt]);
  const entries = periods[month] ?? [];
  const intervals = useMemo(() => mode === 'exact' && calendar
    ? periodEntries(calendar, month, 'all', filters) : entries, [calendar, month, filters, mode, entries]);
  const count = filterCount(filters);
  const previous = adjacentPeriod(year, month, -1);
  const next = adjacentPeriod(year, month, 1);
  const current = year === currentYear && month === currentMonth;

  useEffect(() => {
    const timer = window.setInterval(() => setNow(Date.now()), 60000);
    return () => window.clearInterval(timer);
  }, []);

  useEffect(() => {
    if (!toast) return;
    const timer = window.setTimeout(() => setToast(null), 3000);
    return () => window.clearTimeout(timer);
  }, [toast]);

  const copy = useCallback(async (items: Entry[], annual = false) => {
    if (!items.length) {
      setToast({ text: t.nothing, error: true });
      return;
    }
    try {
      const text = copyText(items, zone, language, detailed, annual);
      const ok = await ClipboardSetText(text);
      setToast({ text: ok ? `${t.copied}: ${items.length}` : t.error, error: !ok });
    } catch {
      setToast({ text: t.error, error: true });
    }
  }, [zone, language, detailed, t]);

  function select(y: number, m: number) {
    setJump(false);
    if (m) setCopyMonth(m);

    if (y !== year || m !== month) onPeriod(y, m);
  }


  function goToday() {
    const time = Date.now();
    const [y, m] = dateKey(time).split('-').map(Number);
    setNow(time);

    setJump(true);
    setCopyMonth(m);
    if (y !== year || m !== month) onPeriod(y, m);
  }

  const jumped = useCallback(() => setJump(false), []);

  return (
    <div className="tc-calendar">
      <aside className="tc-sidebar">
        {profiles}
        <nav className="tc-periods" aria-label={t.year}>
          <label><Icon name="calendar" />{t.year}
            <select value={year} onChange={event => select(Number(event.target.value), month)}>
              {years.map(value => <option key={value}>{value}</option>)}
            </select>
          </label>
          {[t.annual, ...monthNames].map((name, i) => (
            <button key={i} type="button" aria-current={month === i ? 'true' : undefined}
              onClick={() => select(year, i)}>
              {name}{year === currentYear && i === currentMonth && <i />}
              <span>{periods[i]?.length ?? '—'}</span>
            </button>
          ))}
        </nav>
      </aside>
      <div className="tc-main">
        <div className="tc-toolbar">
          <div className="tc-row">
            <div className="tc-navigation">
              <button type="button" title={t.previous} aria-label={t.previous} disabled={previous.year < 1973}
                onClick={() => select(previous.year, previous.month)}><Icon name="chevron" /></button>
              <h2>{month ? `${monthNames[month - 1]} ` : ''}{year}</h2>
              <button type="button" title={t.next} aria-label={t.next} disabled={next.year > 2099}
                onClick={() => select(next.year, next.month)}><Icon name="chevron" /></button>
            </div>
            <button type="button" className="tc-today" onClick={goToday}>{t.today}</button>
            <div className="tc-zone" title={zone}><Icon name="globe" size={15} /><span>{zone}</span></div>
            <button type="button" className="tc-orbs" onClick={onOrbs}><Icon name="settings" />{t.orbs}</button>
            <Popover kind="copy" disabled={!calendar} trigger={<><Icon name="file" />{t.copy}</>}>
              {close => (
                <div className="tc-copy">
                  <div className="tc-segments" role="group" aria-label={t.format}>
                    <button type="button" aria-pressed={!detailed} onClick={() => setDetailed(false)}>{t.brief}</button>
                    <button type="button" aria-pressed={detailed} onClick={() => setDetailed(true)}>{t.detailed}</button>
                  </div>
                  <button type="button" data-copy="selection" disabled={!entries.length} onClick={() => { close(); copy(entries, !month); }}>
                    {t.selection}<span>{entries.length}</span>
                  </button>
                  <div>{t.unfiltered}</div>
                  {!month && (
                    <select aria-label={t.month} value={copyMonth} onChange={event => setCopyMonth(Number(event.target.value))}>
                      {monthNames.map((name, i) => <option key={i} value={i + 1}>{name}</option>)}
                    </select>
                  )}
                  <button type="button" data-copy="month" onClick={() => {
                    close();
                    if (calendar) copy(periodEntries(calendar, month || copyMonth, 'all', unfiltered));
                  }}>{t.wholeMonth}<span>{monthNames[(month || copyMonth) - 1]}</span></button>
                  <button type="button" data-copy="year" onClick={() => {
                    close();
                    if (calendar) copy(periodEntries(calendar, 0, 'all', unfiltered), true);
                  }}>{t.annual}<span>{year}</span></button>
                </div>
              )}
            </Popover>
          </div>
          <div className="tc-row">
            <div className="tc-segments" role="group" aria-label={t.mode}>
              {(['all', 'exact', 'active'] as const).map(value => (
                <button key={value} type="button" title={value === 'all' ? t.periodHint : value === 'exact' ? t.exactHint : undefined}
                  aria-pressed={mode === value} onClick={() => setMode(value)}>
                  {t[value]}{mode === value && calendar && <span>{entries.length}</span>}
                </button>
              ))}
            </div>

            {count > 0 && (
              <button type="button" title={t.reset} aria-label={t.reset} onClick={() => setFilters(defaultFilters)}>
                <Icon name="close" size={14} />
              </button>
            )}
            <Popover kind="filters" trigger={<>{t.filters}{count > 0 && <span>{count}</span>}</>}>
              {() => <TransitFilters filters={filters} onChange={setFilters} />}
            </Popover>
          </div>
        </div>
        {calendar ? (
          <CalendarList key={JSON.stringify([year, month, mode, filters])} entries={entries} zone={zone}
            intervals={intervals} mode={mode} from={calendar.months[month ? month - 1 : 0]} until={calendar.months[month || 12]}
            now={now} annual={!month} monthNames={monthNames} dateKey={dateKey} current={current}
            jump={jump && current && now >= calendar.months[month - 1] && now < calendar.months[month]}
            onJumped={jumped} onCopy={copy} />
        ) : placeholder}
        {toast && (
          <div className="tc-toast" role={toast.error ? 'alert' : 'status'}>
            <Icon name={toast.error ? 'info' : 'check'} />{toast.text}
          </div>
        )}
      </div>
    </div>
  );
}
