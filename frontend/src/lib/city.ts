import type { CitySearchResult } from '../types/app';
import type { ChartMeta } from '../types/chart';
import type { Language } from '../locales';

function localizedValue(english: string | undefined, russian: string | undefined, language: Language): string {
  if (language === 'ru') {
    return russian || english || '';
  }

  return english || russian || '';
}

export function getCityName(city: CitySearchResult, language: Language): string {
  return localizedValue(city.name, city.nameRussian, language);
}

export function getCityDetails(city: CitySearchResult, language: Language): string {
  const region = localizedValue(city.region, city.regionRussian, language);
  const country = localizedValue(city.country, city.countryRussian, language);

  return [region, country].filter(Boolean).join(', ');
}

export function getChartCityName(
  meta: ChartMeta,
  language: Language,
  fallback = '',
): string {
  const name = language === 'ru'
    ? meta.cityRussian || meta.city
    : meta.city;

  return name || fallback || '—';
}
