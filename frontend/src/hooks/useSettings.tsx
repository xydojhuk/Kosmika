import { createContext, useContext, useState, type ReactNode } from 'react';

export const eventLayouts = ['standard', 'date-last', 'date-first'] as const;
export type EventLayout = typeof eventLayouts[number];

interface Settings {
  horaryEventLayout: EventLayout;
  setHoraryEventLayout: (layout: EventLayout) => void;
}

const SettingsContext = createContext<Settings | null>(null);
const EVENT_LAYOUT_KEY = 'kosmika.horary-event-layout';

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

  function setHoraryEventLayout(layout: EventLayout) {
    setLayout(layout);
    try {
      localStorage.setItem(EVENT_LAYOUT_KEY, layout);
    } catch {
    }
  }

  return (
    <SettingsContext.Provider value={{ horaryEventLayout, setHoraryEventLayout }}>
      {children}
    </SettingsContext.Provider>
  );
}

export function useSettings(): Settings {
  const settings = useContext(SettingsContext);
  if (!settings) throw new Error('useSettings must be used within SettingsProvider');
  return settings;
}
