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

interface HoraryChartInfo {
  id: string;
  request: HoraryRequest;
  savedAt: string;
}

export interface ChartSummary extends HoraryChartInfo {
  name: string;
}

export interface SavedHoraryChart extends HoraryChartInfo {
  data: ChartData;
  eventModel?: string;
}

export interface ChartListProps {
  charts: ChartSummary[];
  openingId: string | null;
  onNewChart: () => void;
  onOpenChart: (id: string) => void;
  onCancelOpen: () => void;
  onRenameChart: (id: string, name: string) => Promise<void>;
  onDeleteChart: (id: string) => Promise<void>;
}
