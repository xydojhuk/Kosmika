import { useState } from 'react';
import OverviewTab from './OverviewTab';
import EphemerisTab from './EphemerisTab';
import AspectsTab from './AspectsTab';
import type { ChartData } from '../../../types/chart';
import './RightPanel.css';
import { useLanguage } from '../../../hooks/useLanguage';

type Tab = 'overview' | 'ephemeris' | 'aspects';
export default function RightPanel({ data, eventsFailed }: { data: ChartData; eventsFailed: boolean }) {
  const { t } = useLanguage();
  const tabs: Array<{ id: Tab; label: string }> = [
    { id: 'overview', label: t('tabOverview') },
    { id: 'ephemeris', label: t('tabEphemeris') },
    { id: 'aspects', label: t('tabAspects') },
  ];
  const [tab, setTab] = useState<Tab>('overview');
  return (
    <aside className="rightpanel">
      <div className="tabs" role="tablist">
        {tabs.map((t) => (
          <button
            key={t.id}
            type="button"
            role="tab"
            aria-selected={tab === t.id}
            className={'tabs__tab' + (tab === t.id ? ' is-active' : '')}
            onClick={() => setTab(t.id)}
          >
            {t.label}
          </button>
        ))}
      </div>
      <div className="rightpanel__scroll">
        {tab === 'overview' && <OverviewTab data={data} eventsFailed={eventsFailed} />}
        {tab === 'ephemeris' && <EphemerisTab data={data} />}
        {tab === 'aspects' && <AspectsTab data={data} />}
      </div>
    </aside>
  );
}
