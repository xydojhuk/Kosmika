import type { ChartData } from "./chart";

export interface CitySearchResult {
  id: string;
  name: string;
  nameRussian?: string;
  region: string;
  regionRussian?: string;
  country: string;
  countryRussian?: string;
  countryCode: string;
  latitude: number;
  longitude: number;
  timezone: string;
}

export interface HoraryRequest {
  cityId: string;
  city: string;
  date: string;
  time: string;
}

export interface SavedHoraryChart {
  id: string;
  request: HoraryRequest;
  data: ChartData;
  eventModel?: string;
  savedAt: string;
}
