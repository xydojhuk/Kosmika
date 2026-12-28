import { useEffect, useRef, useState, type FormEvent } from "react";
import Modal from "../ui/Modal";
import { BuildChart, SearchCities } from '../../../wailsjs/go/main/App';

import type { ChartData } from "../../types/chart";
import type { CitySearchResult, HoraryRequest } from "../../types/app";
import { useLanguage } from '../../hooks/useLanguage';
import { getCityDetails, getCityName } from '../../lib/city';

import './NewHoraryModal.css'

interface Props {
  onClose: () => void;
  onCreated: (request: HoraryRequest, data: ChartData) => Promise<void>;
  chartsLoading: boolean;
  engineReady: boolean;
  engineLoading: boolean;
  engineError: string;
}

function getCurrentDateTime() {
  const now = new Date();

  const pad = (value: number) => String(value).padStart(2, '0')

  return {
    date: `${now.getFullYear()}-${pad(now.getMonth() + 1)}-${pad(now.getDate())}`,
    time: `${pad(now.getHours())}:${pad(now.getMinutes())}`,
  };
}

export default function NewHoraryModal({
  onClose,
  onCreated,
  chartsLoading,
  engineReady,
  engineLoading,
  engineError,
}: Props) {
  const { language, t } = useLanguage();
  const initial = getCurrentDateTime()

  const [date, setDate] = useState(initial.date);
  const [time, setTime] = useState(initial.time);

  const [cityQuery, setCityQuery] = useState('');
  const [selectedCity, setSelectedCity] = useState<CitySearchResult | null>(null);

  const [cities, setCities] = useState<CitySearchResult[]>([]);
  const [searching, setSearching] = useState(false);

  const [loading, setLoading] = useState(false);
  const pending = useRef(false);
  useEffect(() => () => { pending.current = false; }, []);
  const [error, setError] = useState('');

  useEffect(() => {
    const query = cityQuery.trim();

    if (!engineReady || query.length < 2) {
      setCities([]);
      setSearching(false);
      return;
    }

    let cancelled = false;

    const timeout = window.setTimeout(async () => {
      setSearching(true);
      setError('');

      try {
        const result = await SearchCities(query, 15) as unknown as CitySearchResult[];

        if (!cancelled) {
          setCities(result);
        }
      } catch (err) {
        if (!cancelled) {
          setCities([]);
          setError(String(err));
        }
      } finally {
        if (!cancelled) {
          setSearching(false);
        }
      }
    }, 250);

    return () => {
      cancelled = true;
      window.clearTimeout(timeout);
    };
  }, [cityQuery, engineReady]);

  function chooseCity(city: CitySearchResult) {
    setSelectedCity(city);
    setCityQuery('');
    setCities([]);
    setError('');
  }

  function changeCity() {
    setSelectedCity(null);
    setCityQuery('');
    setCities([]);
  }

  async function createChart(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();

    if (pending.current || chartsLoading) return;
    if (!selectedCity) {
      setError(t('chooseCityFirst'));
      return;
    }

    pending.current = true;
    setLoading(true);
    setError('');

    const request: HoraryRequest = {
      cityId: selectedCity.id,
      city: selectedCity.name,
      date,
      time,
    }

    try {
      const result = await BuildChart(request) as ChartData;

      if (!pending.current) return;
      try {
        await onCreated(request, result);
      } catch (err) {
        setError(`${t('chartSaveFailed')} ${String(err)}`);
      }
    } catch (err) {
      if (pending.current) setError(String(err));
    } finally {
      pending.current = false;
      setLoading(false);
    }
  }

  return (
    <Modal title={t('newChartTitle')} onClose={() => { if (!pending.current) onClose(); }}>
      <form className="horary-form" onSubmit={createChart}>
        <div className="horary-form__grid">
          <label className="horary-field">
            <span>{t('date')}</span>
            <input
              type="date"
              disabled={loading}
              value={date}
              onChange={(e) => setDate(e.target.value)}
              required
            />
          </label>

          <label className="horary-field">
            <span>{t('time')}</span>
            <input
              type="time"
              disabled={loading}
              value={time}
              onChange={(e) => setTime(e.target.value)}
              required
            />
          </label>
        </div>

        <div className="horary-field">
          <span>{t('city')}</span>

          {selectedCity ? (
            <div className="selected-city">
              <div className="selected-city__main">
                <strong>{getCityName(selectedCity, language)}</strong>
                <span>{getCityDetails(selectedCity, language)}</span>
                <small>{selectedCity.timezone}</small>
              </div>

              <button
                type="button"
                className="selected-city__change"
                onClick={changeCity}
                disabled={loading}
              >
                {t('change')}
              </button>
            </div>
          ) : (
            <>
              <input
                type="text"
                value={cityQuery}
                onChange={(e) => setCityQuery(e.target.value)}
                placeholder={
                  engineReady
                    ? t('citySearchPlaceholder')
                    : t('loadingCityDatabase')
                }
                autoComplete="off"
                disabled={!engineReady}
              />

              <div className="city-results">
                {engineError && (
                  <div className="city-results__message">
                    {t('engineInitializationFailed')} {engineError}
                  </div>
                )}

                {searching && (
                  <div className="city-results__message">
                    {t('searchingCities')}
                  </div>
                )}

                {!searching && cityQuery.trim().length >= 2 && cities.length === 0 && !error && (
                  <div className="city-results__message">
                    {t('citiesNotFound')}
                  </div>
                )}

                {cities.map((city) => (
                  <button
                    type="button"
                    className="city-result"
                    key={city.id}
                    onClick={() => chooseCity(city)}
                  >
                    <span className="city-result__main">
                      <strong>{getCityName(city, language)}</strong>

                      <small>{getCityDetails(city, language)}</small>
                    </span>

                    <span className="city-result__timezone">
                      {city.timezone}
                    </span>
                  </button>
                ))}
              </div>

              <small className="horary-field__hint">
                {t('citySearchHint')}
              </small>
            </>
          )}
        </div>

        {error && (
          <div className="horary-form__error" role="alert">
            {error}
          </div>
        )}

        <div className="horary-form__footer">
          <button
            type="button"
            className="horary-button horary-button--secondary"
            onClick={onClose}
            disabled={loading}
          >
            {t('cancel')}
          </button>

          <button
            type="submit"
            className="horary-button horary-button--primary"
            disabled={loading || chartsLoading || !engineReady || !selectedCity || !date || !time}
          >
            {chartsLoading ? t('chartsLoading') : loading ? t('calculating') : t('createChart')}
          </button>
        </div>
      </form>
    </Modal>
  )
}
