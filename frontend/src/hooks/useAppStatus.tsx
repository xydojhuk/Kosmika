import { createContext, useContext, useEffect, useState } from 'react';
import type { ReactNode } from 'react';
import { GetAppStatus } from '../../wailsjs/go/main/App';
import type { main } from '../../wailsjs/go/models';

type AppStatus = main.AppStatus;

const AppStatusContext = createContext<AppStatus>({
  ready: false,
  loading: true,
  error: '',
});

export function AppStatusProvider({ children }: { children: ReactNode }) {
  const [status, setStatus] = useState<AppStatus>({
    ready: false,
    loading: true,
    error: '',
  });

  useEffect(() => {
    let cancelled = false;
    let timeoutId: number | undefined;
        let delay = 20;

    async function pollStatus() {
      try {
        const nextStatus = await GetAppStatus();
        if (cancelled) return;

        setStatus(nextStatus);

        if (nextStatus.ready || nextStatus.error) return;
      } catch (error) {
        if (!cancelled) {
          setStatus({
            ready: false,
            loading: false,
            error: String(error),
          });
        }
        return;
      }

      timeoutId = window.setTimeout(pollStatus, delay);
            delay = Math.min(400, delay * 2);
    }

    void pollStatus();

    return () => {
      cancelled = true;
      if (timeoutId !== undefined) window.clearTimeout(timeoutId);
    };
  }, []);

  return (
    <AppStatusContext.Provider value={status}>
      {children}
    </AppStatusContext.Provider>
  );
}

export function useAppStatus() {
  return useContext(AppStatusContext);
}
