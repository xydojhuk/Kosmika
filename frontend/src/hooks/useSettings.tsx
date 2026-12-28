import { createContext, useContext, useState, type ReactNode } from 'react';

import { aspects, type Orbs } from '../features/transits/types';

export const eventLayouts = ['standard', 'date-last', 'date-first'] as const;
export type EventLayout = typeof eventLayouts[number];

interface Settings {
  transitOrbs: Orbs;
  setTransitOrbs: (orbs: Orbs) => void;
  horaryEventLayout: EventLayout;
  setHoraryEventLayout: (layout: EventLayout) => void;
}

const SettingsContext = createContext<Settings | null>(null);
const EVENT_LAYOUT_KEY = 'kosmika.horary-event-layout';

const ORBS_KEY = 'kosmika.transit-orbs.v1';

function loadTransitOrbs(): Orbs {
  const defaults = { conjunction: 60, sextile: 60, square: 60, trine: 60, opposition: 60 };
  try {
    const value = JSON.parse(localStorage.getItem(ORBS_KEY) ?? 'null');
    for (const aspect of aspects) {
      const orb = value?.[aspect];
      if (Number.isInteger(orb) && orb >= 1 && orb <= 300) defaults[aspect] = orb;
    }
  } catch {
  }
  return defaults;
}

function loadEventLayout(): EventLayout {
  try {
    const saved = localStorage.getItem(EVENT_LAYOUT_KEY);
    return eventLayouts.find(layout => layout === saved) ?? 'standard';
  } catch {
    return 'standard';
  }
}

export function SettingsProvider({ children }: { children: ReactNode }) {
  const [horaryEventLayout, setLayout] = useState(loadEventLayout);
  const [transitOrbs, setOrbs] = useState(loadTransitOrbs);

  function setTransitOrbs(orbs: Orbs) {
    if (aspects.every(key => orbs[key] === transitOrbs[key])) return;
    setOrbs(orbs);
    try {
      localStorage.setItem(ORBS_KEY, JSON.stringify(orbs));
    } catch {
    }
  }

  function setHoraryEventLayout(layout: EventLayout) {
    setLayout(layout);
    try {
      localStorage.setItem(EVENT_LAYOUT_KEY, layout);
    } catch {
    }
  }

  return (
    <SettingsContext.Provider value={{ horaryEventLayout, setHoraryEventLayout, transitOrbs, setTransitOrbs }}>
      {children}
    </SettingsContext.Provider>
  );
}

export function useSettings(): Settings {
  const settings = useContext(SettingsContext);
  if (!settings) throw new Error('useSettings must be used within SettingsProvider');
  return settings;
}
