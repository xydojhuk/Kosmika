import { planetPresets } from './types';
import type { Calendar, Entry, Interval } from './types';

export type Mode = 'all' | 'exact' | 'active';

type Preset = keyof typeof planetPresets;

export interface Filters {
  planets: 'default' | 'all' | Preset | string[];
  targets: string[];
  aspects: string[];
}

export const defaultFilters: Filters = { planets: 'default', targets: [], aspects: [] };
export const unfiltered: Filters = { ...defaultFilters, planets: 'all' };

export function filterCount({ planets, targets, aspects }: Filters) {
  return targets.length + aspects.length + (Array.isArray(planets) ? planets.length : Number(planets !== 'default'));
}

export function includesPlanet(selection: Filters['planets'], planet: string) {
  if (selection === 'default') return planet !== 'moon';
  if (selection === 'all') return true;
  return (Array.isArray(selection) ? selection : planetPresets[selection]).includes(planet);
}

export function toggleOption(filters: Filters, group: keyof Filters, id: string): Filters {
  const current = filters[group];
  const values = Array.isArray(current) ? current : [];
  const next = values.includes(id) ? values.filter(value => value !== id) : [...values, id];
  return { ...filters, [group]: group === 'planets' && !next.length ? 'default' : next };
}

export function toggleQuick(filters: Filters, key: 'moon' | Preset): Filters {
  if (key === 'moon' && Array.isArray(filters.planets)) return toggleOption(filters, 'planets', 'moon');
  const selection = key === 'moon' ? 'all' : key;
  return { ...filters, planets: filters.planets === selection ? 'default' : selection };
}

function matches({ planet, natal, aspect }: Interval, filters: Filters) {
  return includesPlanet(filters.planets, planet)
    && (!filters.targets.length || filters.targets.includes(natal.id))
    && (!filters.aspects.length || filters.aspects.includes(aspect));
}

export function periodEntries(calendar: Calendar, month: number, mode: Mode = 'all',
  filters: Filters = defaultFilters, now = Date.now()): Entry[] {
  const from = calendar.months[month ? month - 1 : 0];
  const until = calendar.months[month || 12];
  const entries: Entry[] = [];
  for (const interval of calendar.intervals ?? []) {
    if (!matches(interval, filters)) continue;
    if (mode === 'exact') {
      for (const pass of interval.passes ?? []) {
        if (pass.at >= from && pass.at < until) entries.push({ interval, pass, at: pass.at });
      }
      continue;
    }
    const start = interval.start ?? -Infinity;
    const end = interval.end ?? Infinity;
    if (start >= until || end < from) continue;
    if (mode === 'active' && (start > now || end < now)) continue;
    const at = mode === 'active' && now >= from && now < until ? now : Math.max(start, from);
    entries.push({ interval, at });
  }
  return entries.sort((a, b) => a.at - b.at || (a.interval.start ?? -Infinity) - (b.interval.start ?? -Infinity));
}


export function adjacentPeriod(year: number, month: number, step: -1 | 1) {
  if (!month) return { year: year + step, month };
  if (month + step === 0) return { year: year - 1, month: 12 };
  if (month + step === 13) return { year: year + 1, month: 1 };
  return { year, month: month + step };
}

export function zonedDate(zone: string) {
  const formatter = new Intl.DateTimeFormat('sv-SE', {
    timeZone: zone, year: 'numeric', month: '2-digit', day: '2-digit',
  });
  return formatter.format;
}

function nextDay(start: number, until: number, key: string, dateKey: (at: number) => string) {
  const estimate = Math.min(start + 86_400_000, until);
  if (dateKey(estimate - 1) === key && (estimate === until || dateKey(estimate) !== key)) return estimate;
  let left = start + 1;
  let right = until;
  while (left < right) {
    const mid = Math.floor((left + right) / 2);
    if (dateKey(mid) === key) left = mid + 1;
    else right = mid;
  }
  return left;
}

export function groupDays(entries: Entry[], intervals: Entry[], mode: Mode, from: number, until: number,
  dateKey: (at: number) => string, today?: string) {
  const days: { key: string; at: number; entries: Entry[]; additional: Entry[] }[] = [];
  let pending: Interval[] = [];
  let index = 0;
  let next = 0;
  for (let at = from; at < until;) {
    const key = dateKey(at);
    const end = nextDay(at, until, key, dateKey);
    const first = index;
    while (index < entries.length && entries[index].at < end) index++;
    const items = entries.slice(first, index);
    if (mode !== 'active') {
      while (next < intervals.length && intervals[next].at < end) pending.push(intervals[next++].interval);
      pending = pending.filter(interval => interval.end == null || interval.end >= at);
    }
    if (items.length || key === today || (mode === 'all' && pending.length)) {
      const shown = new Set(items.map(entry => entry.interval.id));
      const additional = pending.filter(interval => !shown.has(interval.id)).map(interval => ({
        interval,
        at: Math.max(interval.start ?? at, at),
        exactOnDay: (interval.passes ?? []).some(pass => pass.at >= at && pass.at < end),
      }));
      days.push({ key, at, entries: items, additional });
    }
    at = end;
  }
  return days;
}
