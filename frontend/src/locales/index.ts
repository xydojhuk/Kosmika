import en, { aspectNames as aspectsEN, bodyNames as bodiesEN, signNames as signsEN } from './en';
import ru, { aspectNames as aspectsRU, bodyNames as bodiesRU, signNames as signsRU } from './ru';

export type Language = 'en' | 'ru';
export type TranslationKey = keyof typeof en;

export const locales = {
  en: { messages: en, bodies: bodiesEN, signs: signsEN, aspects: aspectsEN },
  ru: { messages: ru, bodies: bodiesRU, signs: signsRU, aspects: aspectsRU },
} as const;

export function translate(language: Language, key: TranslationKey): string {
  return locales[language].messages[key];
}

export function getBodyName(language: Language, id: string, fallback?: string): string {
  const names = locales[language].bodies as Record<string, string>;
  return names[id] ?? fallback ?? id;
}

export function getSignName(language: Language, index: number): string {
  return locales[language].signs[index] ?? '';
}

export function getAspectName(language: Language, id: string): string {
  const names = locales[language].aspects as Record<string, string>;
  return names[id] ?? id;
}
