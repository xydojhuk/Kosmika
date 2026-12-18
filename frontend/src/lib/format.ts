import type { Language } from '../locales';

const pad = (n: number): string => String(n).padStart(2, '0');

export function formatDate(localTime = '', language: Language = 'en'): string {
  const [date = ''] = localTime.split(' ');
  const [year, month, day] = date.split('-').map(Number);

  if (!year || !month || !day) {
    return '';
  }

  const value = new Date(year, month - 1, day);
  return new Intl.DateTimeFormat(language === 'ru' ? 'ru-RU' : 'en-US', {
    day: 'numeric',
    month: 'short',
    year: 'numeric',
  }).format(value);
}

export function formatTime(localTime = ''): string {
  const [, time = ''] = localTime.split(' ');
  return time.slice(0, 5);
}

export function formatOffset(localTime?: string, utcTime?: string, offsetMinutes?: number): string {
  let mins = offsetMinutes;
  if (mins === undefined) {
    if (!localTime || !utcTime) return '';
    const local = Date.parse(localTime.replace(' ', 'T') + 'Z');
    const utc = Date.parse(utcTime);
    if (Number.isNaN(local) || Number.isNaN(utc)) return '';
    mins = Math.round((local - utc) / 60000);
  }
  const sign = mins < 0 ? '-' : '+';
  const abs = Math.abs(mins);
  const h = Math.floor(abs / 60);
  const m = abs % 60;
  return m ? `${sign}${pad(h)}:${pad(m)}` : `${sign}${pad(h)}`;
}

export function formatCoord(value: number | undefined, pos: string, neg: string): string {
  if (typeof value !== 'number') return '';
  const hemi = value >= 0 ? pos : neg;
  const abs = Math.abs(value);
  let deg = Math.floor(abs);
  let min = Math.floor((abs - deg) * 60);
  let sec = Math.round(((abs - deg) * 60 - min) * 60);
  if (sec === 60) { sec = 0; min += 1; }
  if (min === 60) { min = 0; deg += 1; }
  return `${deg}${hemi}${pad(min)}'${pad(sec)}`;
}
