import assert from 'node:assert/strict';
import test from 'node:test';
import { runnerImport } from 'vite';

const { module: { groupDays, periodEntries, zonedDate, unfiltered } } =
  await runnerImport('./src/features/transits/periods.ts');
const { module: { copyText } } = await runnerImport('./src/features/transits/text.ts');

function interval(planet, aspect, target, start, end, exact = []) {
  return {
    id: `${planet}:${aspect}:${target}`, planet, aspect, angle: 90, orb: 60,
    natal: { id: target, longitude: 213.9894, sign: 7, house: 4 },
    start: start && Date.parse(start), end: end && Date.parse(end),
    passes: exact.map((value, i) => ({ id: String(i), at: Date.parse(value), group: 'a',
      number: i + 1, total: exact.length, longitude: 303.9894, motion: 'direct' })),
  };
}

function selection(calendar, date, zone, mode = 'all', filters, now) {
  const month = Number(date.slice(5, 7));
  const entries = periodEntries(calendar, month, mode, filters, now);
  const intervals = periodEntries(calendar, month, 'all', filters);
  return groupDays(entries, intervals, mode, calendar.months[month - 1], calendar.months[month], zonedDate(zone))
    .find(day => day.key === date);
}

test('December 27 includes slow transits without inventing exact passes or duplicating intervals', () => {
  const zone = 'Europe/Kyiv';
  const calendar = {
    months: Array.from({ length: 13 }, (_, i) => Date.UTC(2026, i, 1, -2)),
    intervals: [
      interval('pluto', 'square', 'moon', '2026-06-24', '2027-01-21', ['2026-08-08', '2026-12-19']),
      interval('jupiter', 'trine', 'mars', '2026-11-16', '2027-01-08', ['2026-12-04', '2026-12-21']),
      interval('pluto', 'conjunction', 'mercury', '2026-11-28', '2027-02-06', ['2027-01-05']),
      interval('sun', 'sextile', 'uranus', '2026-12-26', '2026-12-28', ['2026-12-27T04:32Z']),
      interval('moon', 'square', 'mars', '2026-12-27', '2026-12-28'),
    ],
  };
  const day = selection(calendar, '2026-12-27', zone);
  assert.equal(day.entries.length, 0);
  assert.deepEqual(day.additional.map(e => [e.interval.planet, e.exactOnDay]), [
    ['pluto', false], ['jupiter', false], ['pluto', false], ['sun', true],
  ]);
  assert.equal(day.additional[0].interval.passes.length, 2);
  const exact = selection(calendar, '2026-12-27', zone, 'exact');
  assert.deepEqual(exact.entries.map(e => e.interval.planet), ['sun']);
  assert.deepEqual(exact.additional.map(e => e.interval.planet), ['pluto', 'jupiter', 'pluto']);
  assert.ok(exact.additional.every(e => !e.exactOnDay));
  assert.equal(selection(calendar, '2026-12-27', zone, 'exact', unfiltered).additional.length, 4);
  const active = selection(calendar, '2026-12-27', zone, 'active', undefined, Date.parse('2026-12-27T12:00Z'));
  assert.equal(active.entries.length, 4);
  assert.equal(active.additional.length, 0);
  assert.equal(selection(calendar, '2026-12-29', zone, 'exact'), undefined);
  assert.equal(selection(calendar, '2026-12-29', zone).additional.length, 3);
  assert.equal(periodEntries(calendar, 0).length, 4);
  for (const [lang, label] of [['ru', 'В орбисе'], ['en', 'In orb']]) {
    const text = copyText(day.additional, zone, lang, true, false);
    assert.equal(text.split(label).length - 1, 3);
  }
});

test('Two exact passes in one day keep both cards but no extra orb entry', () => {
  const calendar = {
    months: Array.from({ length: 13 }, (_, i) => Date.UTC(2026, i, 1)),
    intervals: [interval('mercury', 'square', 'mars', '2026-11-30', '2026-12-29',
      ['2026-12-27T04:00Z', '2026-12-27T19:00Z'])],
  };
  const exact = selection(calendar, '2026-12-27', 'UTC', 'exact');
  assert.equal(exact.entries.length, 2);
  assert.equal(exact.additional.length, 0);
  assert.equal(selection(calendar, '2026-12-27', 'UTC').additional.length, 1);
  assert.equal(periodEntries(calendar, 0).length, 1);
  assert.equal(periodEntries(calendar, 0, 'exact').length, 2);
});

for (const [date, start, end] of [
  ['2026-03-08', '2026-03-08T05:00Z', '2026-03-09T04:00Z'],
  ['2026-11-01', '2026-11-01T04:00Z', '2026-11-02T05:00Z'],
]) {
  test(`Local date boundaries in New York on ${date}`, () => {
    const month = Number(date.slice(5, 7));
    const calendar = { months: [], intervals: [
      interval('sun', 'square', 'moon', null, new Date(Date.parse(start) - 1).toISOString()),
      interval('venus', 'square', 'moon', null, start),
      interval('mars', 'square', 'moon', new Date(Date.parse(end) - 1).toISOString(), null, [end]),
      interval('pluto', 'square', 'moon', end, null),
    ] };
    calendar.months[month - 1] = Date.UTC(2026, month - 1, 1, month === 3 ? 5 : 4);
    calendar.months[month] = Date.UTC(2026, month, 1, month === 3 ? 4 : 5);
    const day = selection(calendar, date, 'America/New_York');
    const visible = [...day.entries, ...day.additional];
    assert.deepEqual(visible.map(e => e.interval.planet).sort(), ['mars', 'venus']);
    assert.equal(day.at, Date.parse(start));
    assert.ok(visible.every(e => !e.exactOnDay));
  });
}
