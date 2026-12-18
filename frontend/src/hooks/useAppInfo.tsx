import {
  createContext,
  useContext,
  useEffect,
  useState,
} from 'react';

import type { ReactNode } from 'react';

import { GetAppInfo } from '../../wailsjs/go/main/App';
import type { main } from '../../wailsjs/go/models';

type AppInfo = main.AppInfo;

const AppInfoContext = createContext<AppInfo | null>(null);

export function AppInfoProvider({
  children,
}: {
  children: ReactNode;
}) {
  const [appInfo, setAppInfo] = useState<AppInfo | null>(null);

  useEffect(() => {
    GetAppInfo()
      .then((info) => {
        setAppInfo(info);
        document.title = info.name;
      })
      .catch((error) => {
        console.error('Failed to load application info:', error);
      });
  }, []);

  return (
    <AppInfoContext.Provider value={appInfo}>
      {children}
    </AppInfoContext.Provider>
  );
}

export function useAppInfo() {
  return useContext(AppInfoContext);
}
