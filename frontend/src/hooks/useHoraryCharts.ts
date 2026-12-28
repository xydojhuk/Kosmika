import { useCallback, useEffect, useRef, useState } from 'react';
import {
  BuildChart,
  DeleteHoraryChart,
  HoraryChart,
  HoraryCharts,
  RenameHoraryChart,
  SaveHoraryChart,
} from '../../wailsjs/go/main/App';
import type { ChartSummary, HoraryRequest, SavedHoraryChart } from '../types/app';
import type { ChartData } from '../types/chart';

const LEGACY_KEY = 'kosmika.saved-horary.v1';
const EVENT_MODEL = 'planet-transitions';

type StorageWarning = 'chartsImportFailed' | 'chartsStorageFailed' | 'chartsLoadFailed';

function validRequest(request: HoraryRequest) {
  return typeof request?.city === 'string' && typeof request.cityId === 'string'
    && typeof request.date === 'string' && typeof request.time === 'string';
}

async function listCharts(legacy: string): Promise<ChartSummary[]> {
  const charts: ChartSummary[] = await HoraryCharts(legacy);
  if (!Array.isArray(charts) || charts.some(chart =>
    typeof chart?.id !== 'string' || !chart.id || typeof chart.savedAt !== 'string'
    || typeof chart.name !== 'string' || !validRequest(chart.request)
  )) {
    throw new Error('Invalid chart list');
  }
  return charts;
}

async function initialCharts(warn: (warning: StorageWarning) => void) {
  let legacy: string | null;
  try {
    legacy = localStorage.getItem(LEGACY_KEY);
  } catch {
    warn('chartsStorageFailed');
    return listCharts('');
  }

  let charts: ChartSummary[];
  try {
    charts = await listCharts(legacy ?? '');
  } catch {
    warn(legacy === null ? 'chartsLoadFailed' : 'chartsImportFailed');
    return listCharts('');
  }

  if (legacy !== null) {
    try {
      if (localStorage.getItem(LEGACY_KEY) === legacy) localStorage.removeItem(LEGACY_KEY);
    } catch {
      warn('chartsStorageFailed');
    }
  }
  return charts;
}

function parseChart(payload: string, id: string): SavedHoraryChart {
  const chart: SavedHoraryChart = JSON.parse(payload);
  const data = chart?.data;
  if (chart?.id !== id || !validRequest(chart.request) || typeof chart.savedAt !== 'string'
    || !data?.meta || !data.angles
    || !Array.isArray(data.houses) || !Array.isArray(data.bodies) || !Array.isArray(data.aspects)) {
    throw new Error('Invalid saved chart');
  }
  return { id, request: chart.request, savedAt: chart.savedAt, eventModel: chart.eventModel, data };
}

function useChartList() {
  const [charts, setCharts] = useState<ChartSummary[]>([]);
  const [warning, setWarning] = useState<StorageWarning | null>(null);
  const [status, setStatus] = useState<'loading' | 'ready' | 'failed'>('loading');
  const [attempt, setAttempt] = useState(0);

  useEffect(() => {
    let cancelled = false;

    async function load() {
      if (cancelled) return;
      try {
        const result = await (attempt === 0 ? initialCharts(setWarning) : listCharts(''));
        if (cancelled) return;
        setCharts(result);
        setStatus('ready');
      } catch {
        if (cancelled) return;
        setWarning(current => current === 'chartsLoadFailed' ? null : current);
        setStatus('failed');
      }
    }

    queueMicrotask(load);
    return () => { cancelled = true; };
  }, [attempt]);

  function retry() {
    setStatus('loading');

    setAttempt(value => value + 1);
  }

  return { charts, setCharts, status, warning, dismissWarning: () => setWarning(null), retry };
}

export function useHoraryCharts(engineReady: boolean) {
  const { setCharts, ...list } = useChartList();
  const [activeChart, setActiveChart] = useState<SavedHoraryChart | null>(null);
  const [openingId, setOpeningId] = useState<string | null>(null);
  const [openFailed, setOpenFailed] = useState(false);
  const [deletingId, setDeletingId] = useState<string | null>(null);
  const [eventsError, setEventsError] = useState<'eventsFailed' | 'eventsSaveFailed' | null>(null);
  const selection = useRef(0);

  const cancelOpen = useCallback(() => {
    selection.current++;
    setOpeningId(null);
    setOpenFailed(false);
  }, []);

  function activate(chart: SavedHoraryChart | null) {
    cancelOpen();
    setActiveChart(chart);
    setEventsError(null);
  }

  async function openChart(id: string) {
    if (openingId === id) return;
    const token = ++selection.current;
    setOpeningId(id);
    setOpenFailed(false);
    try {
      const payload = await HoraryChart(id);
      if (token === selection.current) activate(parseChart(payload, id));
    } catch {
      if (token !== selection.current) return;
      setOpeningId(null);
      setOpenFailed(true);
    }
  }

  async function createChart(request: HoraryRequest, data: ChartData) {
    const id = window.crypto?.randomUUID?.() ?? `${Date.now()}-${Math.random().toString(36).slice(2)}`;
    const savedAt = new Date().toISOString();
    const chart = { id, request, data, savedAt, eventModel: EVENT_MODEL };
    await SaveHoraryChart(JSON.stringify(chart), false);
    setCharts(current => [{ id, request, savedAt, name: '' }, ...current]);
    activate(chart);
  }

  async function renameChart(id: string, name: string) {
    await RenameHoraryChart(id, name);
    setCharts(current => current.map(chart => chart.id === id ? { ...chart, name } : chart));
  }

  async function deleteChart(id: string) {
    setDeletingId(id);
    try {
      await DeleteHoraryChart(id);
      setCharts(current => current.filter(chart => chart.id !== id));
      if (activeChart?.id === id) activate(null);
    } finally {
      setDeletingId(null);
    }
  }

  const needsEvents = !!activeChart && (activeChart.eventModel !== EVENT_MODEL || !Array.isArray(activeChart.data.events));
  const deletingActive = deletingId === activeChart?.id;
  useEffect(() => {
    if (!activeChart || !needsEvents || !engineReady || eventsError || deletingActive) return;
    let cancelled = false;
    const chart = activeChart;

    async function updateEvents() {
      try {
        const { events } = await BuildChart(chart.request);
        if (cancelled) return;
        if (!Array.isArray(events)) throw new Error('Invalid chart events');
        const updated = { ...chart, eventModel: EVENT_MODEL, data: { ...chart.data, events } };
        try {
          await SaveHoraryChart(JSON.stringify(updated), true);
        } catch {
          if (!cancelled) setEventsError('eventsSaveFailed');
        }
        if (!cancelled) setActiveChart(current => current === chart ? updated : current);
      } catch {
        if (!cancelled) setEventsError('eventsFailed');
      }
    }

    void updateEvents();
    return () => { cancelled = true; };
  }, [activeChart, needsEvents, engineReady, eventsError, deletingActive]);

  return {
    ...list, activeChart, openingId, openFailed, needsEvents, eventsError,
    cancelOpen, openChart, createChart, renameChart, deleteChart, goHome: () => activate(null),
  };
}
