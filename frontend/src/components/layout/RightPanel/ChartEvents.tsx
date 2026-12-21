import BodyGlyph from '../../ui/BodyGlyph';
import Spoiler from '../../ui/Spoiler';
import { useLanguage } from '../../../hooks/useLanguage';
import { formatTime } from '../../../lib/format';
import type { ChartEvent } from '../../../types/chart';

function formatOrb({ orb, offsetSeconds }: ChartEvent) {
  const minutes = Math.round(orb * 60);
  const sign = offsetSeconds < 0 ? '−' : offsetSeconds > 0 ? '+' : '';
  return `${sign}${Math.floor(minutes / 60)}°${String(minutes % 60).padStart(2, '0')}′`;
}

function formatDuration(offset: number, t: ReturnType<typeof useLanguage>['t']) {
  if (offset === 0) return t('eventExact');
  const seconds = Math.abs(offset);
  const days = Math.floor(seconds / 86400);
  const hours = Math.floor(seconds / 3600) % 24;
  const minutes = Math.floor(seconds / 60) % 60;
  const rest = seconds % 60;
  const time = [
    days && `${days} ${t('eventDay')}`,
    hours && `${hours} ${t('eventHour')}`,
    minutes && `${minutes} ${t('eventMinute')}`,
    !days && rest && `${rest} ${t('eventSecond')}`,
  ].filter(Boolean).join(' ');
  return t(offset < 0 ? 'eventPast' : 'eventFuture').replace('{time}', time);
}

function EventRow({ event }: { event: ChartEvent }) {
  const { t, bodyName, aspectName } = useLanguage();
  const { a, b, type, localTime, offsetSeconds } = event;
  const label = `${bodyName(a)} — ${aspectName(type)} — ${bodyName(b)}`;
  const date = localTime.slice(0, 10).split('-').reverse().join('.');

  return (
    <li className="chart-event">
      <span className="chart-event__glyphs" role="img" aria-label={label} title={label} tabIndex={0}>
        <BodyGlyph name={a} />
        <BodyGlyph name={type} kind="aspect" size={16} />
        <BodyGlyph name={b} />
      </span>
      <time dateTime={localTime.replace(' ', 'T')} title={`${date} ${localTime.slice(11)}`}>{date} {formatTime(localTime)}</time>
      <span className="chart-event__orb" title={t('eventOrb')}>
        <span className="chart-event__sr">{t('eventOrb')}: </span>{formatOrb(event)}
      </span>
      <span className="chart-event__duration">{formatDuration(offsetSeconds, t)}</span>
      <span className="chart-event__names" aria-hidden="true">{label}</span>
    </li>
  );
}

function EventGroup({ title, events, empty }: { title: string; events: ChartEvent[]; empty?: string }) {
  return (
    <Spoiler title={title} defaultOpen badge={String(events.length)}>
      {events.length ? (
        <ol className="chart-events" aria-label={title}>
          {events.map(event => (
            <EventRow key={`${event.offsetSeconds}:${event.a}:${event.type}:${event.b}`} event={event} />
          ))}
        </ol>
      ) : <p className="chart-events__note">{empty}</p>}
    </Spoiler>
  );
}

export default function ChartEvents({ events }: { events: ChartEvent[] }) {
  const { t } = useLanguage();
  const past: ChartEvent[] = [];
  const exact: ChartEvent[] = [];
  const future: ChartEvent[] = [];
  for (const event of events) {
    if (event.offsetSeconds < 0) past.push(event);
    else if (event.offsetSeconds > 0) future.push(event);
    else exact.push(event);
  }

  return (
    <>
      {exact.length > 0 && <EventGroup title={t('eventsAtChartTime')} events={exact} />}
      <EventGroup title={t('pastEvents')} events={past.reverse()} empty={t('noPastEvents')} />
      <EventGroup title={t('futureEvents')} events={future} empty={t('noFutureEvents')} />
    </>
  );
}
