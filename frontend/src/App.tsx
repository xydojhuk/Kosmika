import { lazy, Suspense, useCallback, useEffect, useState, type KeyboardEvent as ReactKeyboardEvent } from 'react';
import TitleBar from './components/layout/TitleBar/TitleBar';
import Sidebar from './components/layout/Sidebar/Sidebar';
import RightPanel from './components/layout/RightPanel/RightPanel';
import ChartPage from './components/layout/ChartPage/ChartPage';
import HomePage from './components/layout/HomePage/HomePage';
import { Icon } from './components/ui/Icon';


import SettingsModal from './components/modals/SettingsModal';
import AboutModal from './components/modals/AboutModal';
import NewHoraryModal from './components/modals/NewHoraryModal';
import LanguageSetupModal from './components/modals/LanguageSetupModal';
import { LanguageProvider, useLanguage } from './hooks/useLanguage';
import { SettingsProvider } from './hooks/useSettings';
import { AppInfoProvider } from './hooks/useAppInfo';
import { AppStatusProvider, useAppStatus } from './hooks/useAppStatus';

import { useHoraryCharts } from './hooks/useHoraryCharts';
import './App.css';

const TransitWorkspace = lazy(() => import('./features/transits/TransitWorkspace'));

const WORKSPACES = [
  { id: 'horaryChart', icon: 'chart' },
  { id: 'transitCalendar', icon: 'calendar' },
] as const;

type WorkspaceId = typeof WORKSPACES[number]['id'];

const mq = (q: string) => typeof window !== 'undefined' && window.matchMedia(q).matches;

function AppContent() {
  const { t, needsLanguageSelection, completeLanguageSelection } = useLanguage();
  const appStatus = useAppStatus();
  const [activeWorkspace, setActiveWorkspace] = useState<WorkspaceId>('horaryChart');
  const [mountedWorkspaces, setMountedWorkspaces] = useState<WorkspaceId[]>(['horaryChart']);
  const history = useHoraryCharts(appStatus.ready);
  const { activeChart, needsEvents, eventsError, cancelOpen } = history;

  const [leftOpen, setLeftOpen] = useState(() => !mq('(max-width: 900px)'));
  const [rightOpen, setRightOpen] = useState(() => !mq('(max-width: 1200px)'));

  const [newHoraryOpen, setNewHoraryOpen] = useState(false)
  const [aboutOpen, setAboutOpen] = useState(false)
  const [settingsOpen, setSettingsOpen] = useState(false)

  const showWorkspaceControls = activeWorkspace === 'horaryChart' && !!activeChart;

  function selectWorkspace(id: WorkspaceId) {
    setActiveWorkspace(id);
    setMountedWorkspaces(ids => ids.includes(id) ? ids : [...ids, id]);
  }

  function handleTabKeyDown(event: ReactKeyboardEvent<HTMLButtonElement>, index: number) {
    const count = WORKSPACES.length;
    let next: number;
    switch (event.key) {
      case 'ArrowLeft': next = (index + count - 1) % count; break;
      case 'ArrowRight': next = (index + 1) % count; break;
      case 'Home': next = 0; break;
      case 'End': next = count - 1; break;
      default: return;
    }
    event.preventDefault();
    const { id } = WORKSPACES[next];
    selectWorkspace(id);
    document.getElementById(`tab-${id}`)?.focus();
  }

  const openNewHorary = useCallback(() => {
    cancelOpen();
    setActiveWorkspace('horaryChart');
    setNewHoraryOpen(true);
  }, [cancelOpen]);

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (!(e.ctrlKey || e.metaKey) || document.querySelector('dialog[open], [role="dialog"][aria-modal="true"]')) return;
      if (e.key.toLowerCase() === 'n' || e.code === 'KeyN') {
        e.preventDefault();
        openNewHorary();
        return;
      }
      if (!showWorkspaceControls) return;
      if (e.key === '\\') { e.preventDefault(); setLeftOpen((v) => !v); }
      if (e.key === '/') { e.preventDefault(); setRightOpen((v) => !v); }
    };
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  }, [openNewHorary, showWorkspaceControls]);

  const chartList = {
    charts: history.charts,
    openingId: history.openingId,
    onNewChart: openNewHorary,
    onOpenChart: history.openChart,
    onCancelOpen: cancelOpen,
    onRenameChart: history.renameChart,
    onDeleteChart: history.deleteChart,
  };

  const panels = {
    horaryChart: (
      <>
        {history.warning && (
          <div className="chart-notice" role="alert">
            {t(history.warning)}
            <button type="button" onClick={history.dismissWarning} aria-label={t('close')}><Icon name="close" /></button>
          </div>
        )}
        {history.status === 'failed' && (
          <div className="chart-notice" role="alert">
            {t('chartsLoadFailed')}
            <button type="button" onClick={history.retry}>{t('retry')}</button>
          </div>
        )}
        {history.openFailed && (
          <div className="chart-notice" role="alert">
            {t('chartOpenFailed')}
            <button type="button" onClick={cancelOpen} aria-label={t('close')}><Icon name="close" /></button>
          </div>
        )}
        {eventsError && <div className="chart-notice" role="alert">{t(eventsError)}</div>}
        {activeChart ? (
          <div className={'workbench' + (leftOpen ? '' : ' no-left') + (rightOpen ? '' : ' no-right')}>
            <div className="col col--left" inert={!leftOpen || history.status === 'loading'}>
              <Sidebar {...chartList} activeChartId={activeChart.id} />
            </div>
            <main className="col col--main">
              <ChartPage data={activeChart.data} />
            </main>
            <div className="col col--right">
              <RightPanel
                data={needsEvents ? { ...activeChart.data, events: undefined } : activeChart.data}
                eventsFailed={!!eventsError || !!appStatus.error}
              />
            </div>
          </div>
        ) : (
          <HomePage {...chartList} status={history.status} />
        )}
      </>
    ),
    transitCalendar: <Suspense fallback={null}><TransitWorkspace /></Suspense>,
  };

  return (
    <div className="app">
      <TitleBar
        leftOpen={leftOpen}
        rightOpen={rightOpen}
        showWorkspaceControls={showWorkspaceControls}
        onToggleLeft={() => setLeftOpen(v => !v)}
        onToggleRight={() => setRightOpen(v => !v)}
        onNewChart={openNewHorary}
        onGoHome={() => {
          setActiveWorkspace('horaryChart');
          history.goHome();
        }}
        onOpenSettings={() => setSettingsOpen(true)}
        onOpenAbout={() => setAboutOpen(true)}
      />

      <div className="workspace-tabs" role="tablist" aria-label={t('workspaces')}>
        {WORKSPACES.map(({ id, icon }, index) => (
          <button
            key={id}
            id={`tab-${id}`}
            type="button"
            role="tab"
            className="workspace-tab"
            aria-selected={activeWorkspace === id}
            aria-controls={`panel-${id}`}
            tabIndex={activeWorkspace === id ? 0 : -1}
            onClick={() => selectWorkspace(id)}
            onKeyDown={event => handleTabKeyDown(event, index)}
          >
            <Icon name={icon} size={15} />
            {t(id)}
          </button>
        ))}
      </div>

      {WORKSPACES.map(({ id }) => (
        <div
          key={id}
          id={`panel-${id}`}
          className="workspace-panel"
          role="tabpanel"
          aria-labelledby={`tab-${id}`}
          tabIndex={0}
          hidden={activeWorkspace !== id}
          inert={newHoraryOpen || settingsOpen || aboutOpen || needsLanguageSelection}
        >
          {mountedWorkspaces.includes(id) && panels[id]}
        </div>
      ))}

      {newHoraryOpen && (
        <NewHoraryModal
          onClose={() => setNewHoraryOpen(false)}
          onCreated={async (request, data) => {
            await history.createChart(request, data);
            setNewHoraryOpen(false);
          }}
          chartsLoading={history.status === 'loading'}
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
          <SettingsProvider>
            <AppContent />
          </SettingsProvider>
        </AppStatusProvider>
      </AppInfoProvider>
    </LanguageProvider>
  );
}
