import { getAspectName, getBodyName, getSignName } from '../../locales';
import type { Language } from '../../locales';
import { interpretation } from './interpretations';

import type { Entry, Interval } from './types';

const en = {
  copy: 'Copy transit', expand: 'Show transit details', collapse: 'Hide transit details',
  start: 'Start', exact: 'Exact', end: 'End', unknown: 'Unknown', none: 'No exact passes',
  moving: 'Transit', fixed: 'Natal', exactOnDay: 'Exact on this day', inOrb: 'In orb',
  harmonious: 'Harmonious', challenging: 'Challenging', neutral: 'Neutral',
  upcoming: 'Upcoming', active: 'Active', ended: 'Ended', past: 'Past', now: 'Exact now',
  status: 'Status', duration: 'Duration', day: 'd', hour: 'h', minute: 'min',
  zone: 'Time zone', natal: 'Natal position', house: 'House', orb: 'Orb',
  longitude: 'Transit longitude', motion: 'Motion', direct: 'Direct', retrograde: 'Retrograde', stationary: 'Stationary',
  passes: 'Exact passes', pass: 'Pass', selected: 'Selected',
  series: 'Pass numbers include related passes in other intervals.',
  reading: 'Interpretation', more: 'Detailed interpretation',
};

const labels: Record<Language, typeof en> = {
  en,
  ru: {
    copy: 'Копировать транзит', expand: 'Раскрыть транзит', collapse: 'Свернуть транзит',
    start: 'Начало', exact: 'Точный аспект', end: 'Конец', unknown: 'Неизвестно', none: 'Нет точных проходов',
    moving: 'Транзит', fixed: 'Натал', exactOnDay: 'Точный в этот день', inOrb: 'В орбисе',
    harmonious: 'Гармоничный', challenging: 'Напряжённый', neutral: 'Нейтральный',
    upcoming: 'Предстоит', active: 'Активен', ended: 'Завершён', past: 'Прошёл', now: 'Точный сейчас',
    status: 'Статус', duration: 'Длительность', day: 'д', hour: 'ч', minute: 'мин',
    zone: 'Часовой пояс', natal: 'Натальное положение', house: 'Дом', orb: 'Орбис',
    longitude: 'Транзитная долгота', motion: 'Движение', direct: 'Прямое', retrograde: 'Ретроградное', stationary: 'Стационарное',
    passes: 'Точные проходы', pass: 'Проход', selected: 'Выбран',
    series: 'Нумерация учитывает связанные проходы в других интервалах.',
    reading: 'Интерпретация', more: 'Подробная интерпретация',
  },
};

function dateFormats(language: Language, zone: string) {
  const format = (options: Intl.DateTimeFormatOptions) =>
    new Intl.DateTimeFormat(language === 'ru' ? 'ru-RU' : 'en-US', { timeZone: zone, ...options }).format;
  return {
    language, zone,
    short: format({ day: '2-digit', month: '2-digit', year: '2-digit' }),
    time: format({ hourCycle: 'h23', hour: '2-digit', minute: '2-digit' }),
    full: format({
      day: 'numeric', month: 'long', year: 'numeric', hourCycle: 'h23',
      hour: '2-digit', minute: '2-digit', second: '2-digit', timeZoneName: 'shortOffset',
    }),
    day: format({ day: 'numeric', month: 'long', year: 'numeric' }),
    month: format({ month: 'long', year: 'numeric' }),
    monthDay: format({ day: 'numeric', month: 'long' }),
  };
}

let cachedDates: ReturnType<typeof dateFormats> | undefined;

function datesFor(language: Language, zone: string) {
  if (cachedDates?.language !== language || cachedDates.zone !== zone) {
    cachedDates = dateFormats(language, zone);
  }
  return cachedDates;
}

function duration({ start, end }: Interval, t: typeof en): string {
  if (start == null || end == null) return t.unknown;
  const minutes = Math.floor((end - start) / 60000);
  if (!minutes) return end === start ? `0 ${t.minute}` : `< 1 ${t.minute}`;
  const days = Math.floor(minutes / 1440);
  const hours = Math.floor(minutes / 60) % 24;
  return [days && `${days} ${t.day}`, hours && `${hours} ${t.hour}`, minutes % 60 && `${minutes % 60} ${t.minute}`]
    .filter(Boolean).join(' ');
}

function position(language: Language, longitude: number, sign = Math.floor(longitude / 30)): string {
  const minutes = Math.floor(longitude * 60) % 1800;
  return `${getSignName(language, sign)} ${Math.floor(minutes / 60)}°${String(minutes % 60).padStart(2, '0')}′`;
}

function intervalStatus({ start, end }: Interval, now: number, t: typeof en): string {
  if (start != null && now < start) return t.upcoming;
  if (end != null && now > end) return t.ended;
  return start != null && end != null ? t.active : t.unknown;
}

export function transitBodyName(language: Language, id: string, fallback = labels[language].unknown) {
  const name = id === 'asc' || id === 'mc' ? id.toUpperCase() : fallback;
  return getBodyName(language, id, name);
}

export function transitText({ interval, pass, exactOnDay }: Entry, zone: string, language: Language, now: number) {
  const { planet, natal, aspect, angle, orb, start, end } = interval;
  const t = labels[language];
  const dates = datesFor(language, zone);
  const date = (at?: number | null) => at == null
    ? { short: t.unknown, full: t.unknown }
    : { short: `${dates.short(at)} ${dates.time(at)}`, full: dates.full(at) };
  const nature = aspect === 'trine' || aspect === 'sextile' ? 'harmonious'
    : aspect === 'square' || aspect === 'opposition' ? 'challenging' : 'neutral';
  const aspectName = getAspectName(language, aspect);
  const body = transitBodyName(language, planet);
  const target = transitBodyName(language, natal.id);
  const all = [...(interval.passes ?? [])];
  if (pass && !all.some(item => item.id === pass.id)) all.push(pass);
  all.sort((a, b) => a.at - b.at);
  const passes = all.map(item => ({
    id: item.id,
    selected: item.id === pass?.id,
    date: date(item.at),
    number: `${item.number}/${item.total}`,
    longitude: position(language, item.longitude),
    motion: item.motion === 'direct' || item.motion === 'retrograde' || item.motion === 'stationary'
      ? t[item.motion] : t.unknown,
    status: item.at > now ? t.upcoming : item.at < now ? t.past : t.now,
  }));
  const selected = passes.find(item => item.selected);
  const status = intervalStatus(interval, now, t);
  const startDate = date(start);
  const endDate = date(end);
  const fields = [
    [t.start, startDate.full], [t.end, endDate.full], [t.duration, duration(interval, t)],
    [t.natal, `${target} · ${position(language, natal.longitude, natal.sign)} · ${t.house} ${natal.house || '—'}`],
    [t.orb, `${Math.floor(orb / 60)}°${String(orb % 60).padStart(2, '0')}′`], [t.status, status],
  ];
  return {
    t, body, target, nature, angle: `${angle}°`, aspect: aspectName === aspect ? t.unknown : aspectName,
    start: startDate, end: endDate, status, fields, passes, selected,
    dayStatus: exactOnDay == null ? undefined : exactOnDay ? t.exactOnDay : t.inOrb,
    series: all.some(item => item.total > all.filter(other => other.group === item.group).length),
    reading: interpretation(interval, language),
  } as const;
}

export function copyText(entries: Entry[], zone: string, language: Language, detailed: boolean, annual: boolean): string {
  if (!entries.length) return '';
  const dates = datesFor(language, zone);
  const t = labels[language];
  const now = Date.now();
  const blocks = [`${t.zone}: ${zone}`];
  let previousDay = '';
  let previousMonth = '';
  for (const entry of [...entries].sort((a, b) => a.at - b.at)) {
    const month = dates.month(entry.at);
    const day = dates.day(entry.at);
    if (annual && month !== previousMonth) blocks.push(month);
    if (day !== previousDay) blocks.push(annual ? dates.monthDay(entry.at) : day);
    previousMonth = month;
    previousDay = day;

    const item = transitText(entry, zone, language, now);
    const lines = [`${t.moving}: ${item.body} — ${item.aspect} ${item.angle} — ${t.fixed}: ${item.target} · ${t[item.nature]}`];
    if (item.dayStatus) lines.push(item.dayStatus);
    if (detailed) {
      for (const [label, value] of item.fields) lines.push(`${label}: ${value}`);
    } else {
      lines.push(`${t.start}: ${item.start.full} · ${t.end}: ${item.end.full}`);
    }
    const passes = item.selected ? [item.selected] : item.passes;
    if (!passes.length) lines.push(t.none);
    for (const pass of passes) {
      const marker = detailed && pass.selected ? ` (${t.selected})` : '';
      lines.push(`${t.exact} · ${t.pass} ${pass.number}${marker}: ${pass.date.full} · ${pass.motion}`);
      if (detailed) lines.push(`${t.longitude}: ${pass.longitude} · ${t.status}: ${pass.status}`);
    }
    if (detailed && item.series) lines.push(t.series);
    if (detailed && item.reading) {
      lines.push(`${t.reading}: ${item.reading.short}`);
      if (item.reading.detailed) lines.push(item.reading.detailed);
    }
    blocks.push(lines.join('\n'));
  }
  return blocks.join('\n\n');
}
