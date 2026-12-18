import { useEffect, useState } from 'react';

import TitleBar from './components/layout/TitleBar/TitleBar';
import Sidebar from './components/layout/Sidebar/Sidebar';
import RightPanel from './components/layout/RightPanel/RightPanel';
import ChartPage from './components/layout/ChartPage/ChartPage';
import HomePage from './components/layout/HomePage/HomePage';

import SettingsModal from './components/modals/SettingsModal';
import AboutModal from './components/modals/AboutModal';
import NewHoraryModal from './components/modals/NewHoraryModal';
import LanguageSetupModal from './components/modals/LanguageSetupModal';
import { LanguageProvider, useLanguage } from './hooks/useLanguage';
import { AppInfoProvider } from './hooks/useAppInfo';
import { AppStatusProvider, useAppStatus } from './hooks/useAppStatus';

import type { ChartData } from './types/chart';
import type { HoraryRequest, SavedHoraryChart } from './types/app';
import './App.css';

const STORAGE_KEY = 'kosmika.saved-horary.v1';

const mq = (q: string) => typeof window !== 'undefined' && window.matchMedia(q).matches;

function loadSavedCharts(): SavedHoraryChart[] {
  try {
    const value = localStorage.getItem(STORAGE_KEY);

    if (!value) {
      return [];
    }

    const parsed: unknown = JSON.parse(value);

    return Array.isArray(parsed) ? parsed as SavedHoraryChart[] : [];
  } catch {
    return [];
  }
}

function AppContent() {
  const { needsLanguageSelection, completeLanguageSelection } = useLanguage();
  const appStatus = useAppStatus();
  const [savedCharts, setSavedCharts] = useState(loadSavedCharts);

  const [activeChartId, setActiveChartId] = useState<string | null>(null);

  const [leftOpen, setLeftOpen] = useState(() => !mq('(max-width: 900px)'));
  const [rightOpen, setRightOpen] = useState(() => !mq('(max-width: 1200px)'));

  const [newHoraryOpen, setNewHoraryOpen] = useState(false)
  const [aboutOpen, setAboutOpen] = useState(false)
  const [settingsOpen, setSettingsOpen] = useState(false)

  const activeChart = savedCharts.find(
    (item) => item.id === activeChartId,
  ) ?? null;

  useEffect(() => {
    try {
      localStorage.setItem(STORAGE_KEY, JSON.stringify(savedCharts))
    } catch (error) {
      console.error('Failed to save chart history:', error)
    }
  }, [savedCharts]);

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (!(e.ctrlKey || e.metaKey)) return;
      if (e.key.toLowerCase() === 'n') { e.preventDefault(); setNewHoraryOpen(true);  }
      if (e.key === '\\') { e.preventDefault(); setLeftOpen((v) => !v); }
      if (e.key === '/') { e.preventDefault(); setRightOpen((v) => !v); }
    };
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  }, []);

  function handleChartCreated(
    request: HoraryRequest,
    data: ChartData,
  ) {
    const id = window.crypto?.randomUUID?.()
      ?? `${Date.now()}-${Math.random().toString(36).slice(2)}`;

    const chart: SavedHoraryChart = {
      id,
      request,
      data,
      savedAt: new Date().toISOString(),
    };

    setSavedCharts((previous) =>
      [chart, ...previous].slice(0, 30)
    );

    setActiveChartId(id);
    setNewHoraryOpen(false);
  }

  function openChart(id: string) {
    setActiveChartId(id);
  }

  return (
    <div className="app">
      <TitleBar
        leftOpen={leftOpen}
        rightOpen={rightOpen}
        showWorkspaceControls={Boolean(activeChart)}
        onToggleLeft={() => setLeftOpen(v => !v)}
        onToggleRight={() => setRightOpen(v => !v)}
        onNewChart={() => setNewHoraryOpen(true)}
        onGoHome={() => setActiveChartId(null)}
        onOpenSettings={() => setSettingsOpen(true)}
        onOpenAbout={() => setAboutOpen(true)}
      />

      {activeChart ? (
        <div
          className={
            'workbench'
            + (leftOpen ? '' : ' no-left')
            + (rightOpen ? '' : ' no-right')
          }
        >
          <div className="col col--left">
            <Sidebar
              charts={savedCharts}
              activeChartId={activeChart.id}
              onNewChart={() => setNewHoraryOpen(true)}
              onSelectChart={openChart}
            />
          </div>

          <main className="col col--main">
            <ChartPage data={activeChart.data} />
          </main>

          <div className="col col--right">
            <RightPanel data={activeChart.data} />
          </div>
        </div>
      ) : (
        <HomePage
          charts={savedCharts}
          onNewChart={() => setNewHoraryOpen(true)}
          onOpenChart={openChart}
        />
      )}

      {newHoraryOpen && (
        <NewHoraryModal
          onClose={() => setNewHoraryOpen(false)}
          onCreated={handleChartCreated}
          engineReady={appStatus.ready}
          engineLoading={appStatus.loading}
          engineError={appStatus.error}
        />
      )}

      {needsLanguageSelection && (
        <LanguageSetupModal onComplete={completeLanguageSelection} />
      )}

      {aboutOpen && (
        <AboutModal onClose={() => setAboutOpen(false)} />
      )}

      {settingsOpen && (
        <SettingsModal onClose={() => setSettingsOpen(false)} />
      )}
    </div>
  );
}

export default function App() {
  return (
    <LanguageProvider>
      <AppInfoProvider>
        <AppStatusProvider>
          <AppContent />
        </AppStatusProvider>
      </AppInfoProvider>
    </LanguageProvider>
  );
}
