import { createContext, useContext, useMemo, useState } from 'react';
import type { ReactNode } from 'react';
import {
  getAspectName,
  getBodyName,
  getSignName,
  translate,
} from '../locales';
import type { Language, TranslationKey } from '../locales';

const STORAGE_KEY = 'kosmika.language';

interface LanguageContextValue {
  language: Language;
  setLanguage: (language: Language) => void;
  needsLanguageSelection: boolean;
  completeLanguageSelection: () => void;
  t: (key: TranslationKey) => string;
  bodyName: (id: string, fallback?: string) => string;
  signName: (index: number) => string;
  aspectName: (id: string) => string;
}

const LanguageContext = createContext<LanguageContextValue | null>(null);

function getInitialLanguage(): { language: Language; needsSelection: boolean } {
  try {
    const saved = localStorage.getItem(STORAGE_KEY);
    if (saved === 'ru' || saved === 'en') {
      return { language: saved, needsSelection: false };
    }
  } catch {
  }

  return { language: 'en', needsSelection: true };
}

export function LanguageProvider({ children }: { children: ReactNode }) {
  const initial = useMemo(getInitialLanguage, []);
  const [language, setLanguageState] = useState<Language>(initial.language);
  const [needsLanguageSelection, setNeedsLanguageSelection] = useState(initial.needsSelection);

  function setLanguage(nextLanguage: Language) {
    setLanguageState(nextLanguage);
    try {
      localStorage.setItem(STORAGE_KEY, nextLanguage);
    } catch {
    }
  }

  function completeLanguageSelection() {
    setNeedsLanguageSelection(false);
  }

  const value: LanguageContextValue = {
    language,
    setLanguage,
    needsLanguageSelection,
    completeLanguageSelection,
    t: (key: TranslationKey) => translate(language, key),
    bodyName: (id, fallback) => getBodyName(language, id, fallback),
    signName: (index) => getSignName(language, index),
    aspectName: (id) => getAspectName(language, id),
  };

  return (
    <LanguageContext.Provider value={value}>
      {children}
    </LanguageContext.Provider>
  );
}

export function useLanguage(): LanguageContextValue {
  const context = useContext(LanguageContext);
  if (!context) {
    throw new Error('useLanguage must be used within LanguageProvider');
  }
  return context;
}
