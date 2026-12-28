import { useLanguage } from '../../hooks/useLanguage';
import BodyGlyph from '../../components/ui/BodyGlyph';
import { aspects, planetPresets, planets, targets } from './types';
import { defaultFilters, filterCount, includesPlanet, toggleOption, toggleQuick } from './periods';
import type { Filters } from './periods';
import { transitBodyName } from './text';

const labels = {
  ru: {
    planets: 'Транзитные планеты', targets: 'Натальные объекты', aspects: 'Аспекты',
    moon: 'Показывать транзитную Луну', slow: 'Только медленные', slowHint: 'От Юпитера до Плутона',
    outer: 'Высшие планеты', hint: 'По умолчанию скрыта только транзитная Луна', reset: 'Сбросить фильтры',
  },
  en: {
    planets: 'Transiting planets', targets: 'Natal objects', aspects: 'Aspects',
    moon: 'Show transiting Moon', slow: 'Slow planets only', slowHint: 'Jupiter through Pluto',
    outer: 'Outer planets', hint: 'Only the transiting Moon is hidden by default', reset: 'Reset filters',
  },
};

const groups = { planets, targets, aspects };

export default function TransitFilters({ filters, onChange }: {
  filters: Filters;
  onChange: (filters: Filters) => void;
}) {
  const { language, aspectName } = useLanguage();
  const t = labels[language];

  return (
    <div className="tc-filters">
      <label className="tc-moon">
        <input type="checkbox" data-filter="moon" checked={includesPlanet(filters.planets, 'moon')}
          onChange={() => onChange(toggleQuick(filters, 'moon'))} />
        {t.moon}
      </label>
      <div className="tc-options tc-presets">
        {(['slow', 'outer'] as const).map(key => (
          <button key={key} type="button" data-filter={key} aria-pressed={filters.planets === key}
            onClick={() => onChange(toggleQuick(filters, key))}>
            {t[key]}
            <span>{key === 'slow' ? t.slowHint : planetPresets.outer.map(id => transitBodyName(language, id)).join(', ')}</span>
          </button>
        ))}
      </div>
      {(Object.keys(groups) as (keyof Filters)[]).map(group => {
        const selected = filters[group];
        return (
          <fieldset key={group} data-group={group}>
            <legend>{t[group]}</legend>
            <div className="tc-options">
              {groups[group].map(id => (
                <button key={id} type="button" data-value={id} aria-pressed={Array.isArray(selected) && selected.includes(id)}
                  onClick={() => onChange(toggleOption(filters, group, id))}>
                  {group === 'planets' && <BodyGlyph name={id} size={16} />}
                  {group === 'aspects' ? aspectName(id) : transitBodyName(language, id, id.toUpperCase())}
                </button>
              ))}
            </div>
          </fieldset>
        );
      })}
      <div className="tc-filter-footer">
        <span>{t.hint}</span>
        <button type="button" disabled={!filterCount(filters)} onClick={() => onChange(defaultFilters)}>{t.reset}</button>
      </div>
    </div>
  );
}
