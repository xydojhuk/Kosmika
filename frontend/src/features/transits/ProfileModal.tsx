import { memo, useEffect, useId, useRef, useState, type FormEvent } from 'react';
import { SearchCities } from '../../../wailsjs/go/main/App';
import Modal from '../../components/ui/Modal';
import { useLanguage } from '../../hooks/useLanguage';
import { getCityDetails, getCityName } from '../../lib/city';
import type { CitySearchResult } from '../../types/app';
import { actions, useModalForm } from './forms';
import type { Profile } from './types';
import './forms.css';

const labels = {
  ru: {
    create: 'Новый профиль', edit: 'Изменить профиль', name: 'Имя',
    date: 'Дата рождения', time: 'Местное время рождения', city: 'Город рождения',
    searchFailed: 'Не удалось найти города. Повтори поиск.',
    latitude: 'Широта (−90…90°)', longitude: 'Долгота (−180…180°)',
    timezone: 'Часовой пояс рождения (IANA)', calendarZone: 'Часовой пояс календаря (IANA)',
    zoneHint: 'Пояс календаря определяет даты и время транзитов и не меняет время рождения.',
    historical: 'Для рождений до 02.01.1973 UTC время вращения Земли оценивается приближённо, без IERS.',
    houses: 'Система домов', koch: 'Кох', saving: 'Сохранение…',
    fold: 'Какое из двух местных времён использовать?', choose: 'Выбери время',
    earlier: 'Первое (до перевода часов)', later: 'Второе (после перевода часов)',
    errors: {
      invalidProfile: 'Проверь имя, дату, время рождения, город и координаты.',
      invalidZone: 'Проверь оба часовых пояса. Укажи названия из базы IANA, например Europe/Moscow.',
      ambiguousTime: 'При переводе часов назад это время наступило дважды. Выбери первое или второе.',
      missingTime: 'При переводе часов вперёд это местное время было пропущено. Проверь время и часовой пояс рождения.',
      birthRange: 'Доступны даты рождения с 1900 года до 03.12.2027 00:00 UTC.',
      invalidHouses: 'Для этих координат и времени не удалось рассчитать дома по системе Коха.',
      calculationFailed: 'Не удалось рассчитать натальную карту. Проверь данные рождения.',
      storageError: 'Не удалось сохранить профиль в хранилище. Повтори попытку.',
      saveFailed: 'Не удалось сохранить профиль. Повтори попытку.',
    },
  },
  en: {
    create: 'New profile', edit: 'Edit profile', name: 'Name',
    date: 'Date of birth', time: 'Local time of birth', city: 'City of birth',
    searchFailed: 'City search failed. Try searching again.',
    latitude: 'Latitude (−90…90°)', longitude: 'Longitude (−180…180°)',
    timezone: 'Birth time zone (IANA)', calendarZone: 'Calendar time zone (IANA)',
    zoneHint: 'The calendar zone determines transit dates and times without changing the birth time.',
    historical: 'For births before 2 Jan 1973 UTC, Earth rotation time is estimated without IERS data.',
    houses: 'House system', koch: 'Koch', saving: 'Saving…',
    fold: 'Which occurrence of this local time?', choose: 'Select a time',
    earlier: 'First (before the clocks went back)', later: 'Second (after the clocks went back)',
    errors: {
      invalidProfile: 'Check the name, birth date, time, city and coordinates.',
      invalidZone: 'Check both time zones. Use IANA names such as Europe/London.',
      ambiguousTime: 'This time occurred twice when the clocks went back. Select the first or second occurrence.',
      missingTime: 'This local time was skipped when the clocks went forward. Check the birth time and time zone.',
      birthRange: 'Birth dates are supported from 1900 through 3 Dec 2027 at 00:00 UTC.',
      invalidHouses: 'Koch houses could not be calculated for these coordinates and time.',
      calculationFailed: 'Could not calculate the natal chart. Check the birth details.',
      storageError: 'Could not write the profile to storage. Try again.',
      saveFailed: 'Could not save the profile. Try again.',
    },
  },
};

type ProfileError = keyof typeof labels.en.errors;

function saveError(error: unknown): ProfileError {
  if (!(error instanceof Error)) return 'saveFailed';
  const code = 'code' in error ? error.code : error.message;
  return typeof code === 'string' && Object.hasOwn(labels.en.errors, code) ? code as ProfileError : 'saveFailed';
}

function newId() {
  if (crypto.randomUUID) return crypto.randomUUID();
  const bytes = crypto.getRandomValues(new Uint8Array(16));
  return Array.from(bytes, byte => byte.toString(16).padStart(2, '0')).join('');
}

const localZone = Intl.DateTimeFormat().resolvedOptions().timeZone || 'UTC';
const ZoneOptions = memo(function ZoneOptions({ id, cityZone }: { id: string; cityZone: string }) {
  const zones = Intl.supportedValuesOf?.('timeZone') ?? ['Europe/Moscow', 'Europe/London', 'America/New_York', 'Asia/Tokyo'];
  const options = new Set([cityZone, localZone, 'UTC', ...zones]);
  return (
    <datalist id={id}>
      {Array.from(options, zone => zone && <option key={zone} value={zone} />)}
    </datalist>
  );
});

function CitySearch({ onChoose }: { onChoose: (city: CitySearchResult) => void }) {
  const { language, t } = useLanguage();
  const text = labels[language];
  const [query, setQuery] = useState('');
  const [cities, setCities] = useState<CitySearchResult[]>([]);
  const [status, setStatus] = useState<'idle' | 'searching' | 'empty' | 'failed'>('idle');
  const hint = useId();

  useEffect(() => {
    const term = query.trim();
    if (term.length < 2) return;
    let cancelled = false;
    const timer = window.setTimeout(async () => {
      try {
        const results = await SearchCities(term, 15);
        if (cancelled) return;
        setCities(results ?? []);
        setStatus(results?.length ? 'idle' : 'empty');
      } catch {
        if (!cancelled) setStatus('failed');
      }
    }, 250);
    return () => {
      cancelled = true;
      window.clearTimeout(timer);
    };
  }, [query]);

  return (
    <div className="transit-form__field">
      <label>
        {text.city}
        <input name="city" autoComplete="off" placeholder={t('citySearchPlaceholder')}
          aria-describedby={hint} value={query} required onChange={event => {
            const value = event.target.value;
            setQuery(value);
            setCities([]);
            setStatus(value.trim().length < 2 ? 'idle' : 'searching');
          }} />
      </label>
      <small id={hint} className="transit-form__hint">{t('citySearchHint')}</small>
      <div role="status" className="transit-form__hint">
        {status === 'searching' && t('searchingCities')}
        {status === 'empty' && t('citiesNotFound')}
        {status === 'failed' && text.searchFailed}
      </div>
      {cities.length > 0 && (
        <div className="transit-form__results">
          {cities.map(city => (
            <button type="button" key={city.id} onClick={() => onChoose(city)}>
              <span><strong>{getCityName(city, language)}</strong> {getCityDetails(city, language)}</span>
              <small>{city.timezone}</small>
            </button>
          ))}
        </div>
      )}
    </div>
  );
}

interface Props {
  profile?: Profile;
  onSave: (p: Profile) => Promise<void>;
  onClose: () => void;
}

export default function ProfileModal({ profile, onSave, onClose }: Props) {
  const { language, t } = useLanguage();
  const text = labels[language];
  const form = useModalForm();
  const zones = useId();
  const zoneHint = useId();
  const errorId = useId();
  const [id] = useState(() => profile?.id ?? newId());
  const [place, setPlace] = useState<Pick<Profile, 'city' | 'latitude' | 'longitude' | 'timezone'> | undefined>(profile);
  const [date, setDate] = useState(profile?.date ?? '');
  const [fold, setFold] = useState(profile?.fold ?? '');
  const [ambiguous, setAmbiguous] = useState(Boolean(profile?.fold));
  const [error, setError] = useState<ProfileError | 'chooseCityFirst' | null>(null);
  const [saving, setSaving] = useState(false);
  const pending = useRef(false);

  function resetFold() {
    setAmbiguous(false);
    setFold('');
  }

  function chooseCity(result?: CitySearchResult) {
    setPlace(result && {
      city: getCityName(result, language), latitude: result.latitude,
      longitude: result.longitude, timezone: result.timezone,
    });
    resetFold();
    setError(null);
    requestAnimationFrame(() => form.current?.querySelector<HTMLInputElement>(result ? '[name="latitude"]' : '[name="city"]')?.focus());
  }

  useEffect(() => {
    if (!error) return;
    const fields = form.current;
    const target = error === 'ambiguousTime' ? '[name="fold"]' : '[role="alert"]';
    fields?.querySelector<HTMLElement>(target)?.focus();
  }, [error]);

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (pending.current) return;
    const fields = event.currentTarget;
    const data = new FormData(fields);
    const value = (key: string) => String(data.get(key) ?? '').trim();
    if (!place?.city) {
      setError('chooseCityFirst');
      return;
    }
    if (!value('timezone') || !value('calendarZone')) {
      setError('invalidZone');
      return;
    }
    if (ambiguous && !fold) {
      setError('ambiguousTime');
      return;
    }
    if (!fields.checkValidity() || !value('name')) {
      setError('invalidProfile');
      return;
    }
    const time = value('time');
    pending.current = true;
    setSaving(true);
    setError(null);
    try {
      await onSave({
        id, name: value('name'), date: value('date'), time: time.length === 5 ? `${time}:00` : time,
        city: place.city, latitude: Number(value('latitude')), longitude: Number(value('longitude')),
        timezone: value('timezone'), calendarZone: value('calendarZone'), houseSystem: 'koch', fold,
      });
    } catch (reason) {
      const code = saveError(reason);
      if (code === 'ambiguousTime') setAmbiguous(true);
      setError(code);
    } finally {
      pending.current = false;
      setSaving(false);
    }
  }

  function close() {
    if (!pending.current) onClose();
  }

  return (
    <Modal title={profile ? text.edit : text.create} onClose={close}>
      <form ref={form} className="transit-form" lang={language} onSubmit={submit} noValidate
        onChange={() => setError(null)} aria-busy={saving}>
        <fieldset disabled={saving} className="transit-form__fields">
          <label>{text.name}<input name="name" defaultValue={profile?.name} required /></label>
          <div className="transit-form__pair">
            <label>{text.date}<input name="date" type="date" value={date} onChange={e => { setDate(e.target.value); resetFold(); }} required /></label>
            <label>{text.time}<input name="time" type="time" step={1} defaultValue={profile?.time} onChange={resetFold} required /></label>
          </div>
          {date && date <= '1973-01-02' && <p className="transit-form__hint">{text.historical}</p>}
          {place?.city ? (
            <div className="transit-form__city">
              <div><span>{text.city}</span><strong>{place.city}</strong></div>
              <button type="button" onClick={() => chooseCity()}>{t('change')}</button>
            </div>
          ) : <CitySearch onChoose={chooseCity} />}
          <div className="transit-form__pair" key={place?.city}>
            <label>{text.latitude}
              <input name="latitude" type="number" min={-90} max={90} step="any" defaultValue={place?.latitude} required />
            </label>
            <label>{text.longitude}
              <input name="longitude" type="number" min={-180} max={180} step="any" defaultValue={place?.longitude} required />
            </label>
          </div>
          <div className="transit-form__pair">
            <label>{text.timezone}
              <input key={place?.city} name="timezone" list={zones} defaultValue={place?.timezone} placeholder="Europe/Moscow"
                autoComplete="off" spellCheck={false} required onChange={resetFold} />
            </label>
            <label>{text.calendarZone}
              <input name="calendarZone" list={zones} defaultValue={profile?.calendarZone ?? localZone}
                autoComplete="off" spellCheck={false} required aria-describedby={zoneHint} />
            </label>
          </div>
          <ZoneOptions id={zones} cityZone={place?.timezone ?? ''} />
          <p id={zoneHint} className="transit-form__hint">{text.zoneHint}</p>
          {ambiguous && (
            <label>{text.fold}
              <select name="fold" value={fold} onChange={event => setFold(event.target.value)} required
                aria-invalid={error === 'ambiguousTime'} aria-describedby={error === 'ambiguousTime' ? errorId : undefined}>
                <option value="" disabled>{text.choose}</option>
                <option value="earlier">{text.earlier}</option>
                <option value="later">{text.later}</option>
              </select>
            </label>
          )}
          <div className="transit-form__houses">{text.houses}: <strong>{text.koch}</strong></div>
          {error && (
            <p role="alert" id={errorId} tabIndex={-1} className="transit-form__error">
              {error === 'chooseCityFirst' ? t(error) : text.errors[error]}
            </p>
          )}
          <div className="transit-form__actions">
            <button type="button" onClick={close}>{actions[language].cancel}</button>
            <button type="submit">{saving ? text.saving : actions[language].save}</button>
          </div>
        </fieldset>
      </form>
    </Modal>
  );
}
