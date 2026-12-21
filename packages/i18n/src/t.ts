import {
  DEFAULT_LOCALE,
  LOCALES,
  catalogs,
  en,
  type Locale,
  type TranslationKey,
  type TranslationParams,
} from "./catalogs.ts";

export function resolveLocale(value: string | null | undefined): Locale {
  return value && LOCALES.includes(value as Locale) ? (value as Locale) : DEFAULT_LOCALE;
}

function interpolate(template: string, params?: TranslationParams): string {
  if (!params) return template;
  return template.replace(/\{\{(\w+)\}\}/g, (match, key: string) => {
    const value = params[key];
    return value === undefined ? match : String(value);
  });
}

export function t(locale: Locale, key: TranslationKey, params?: TranslationParams): string {
  return interpolate(catalogs[locale]?.[key] ?? en[key], params);
}

export function hasTranslation(locale: Locale, key: TranslationKey): boolean {
  return catalogs[locale]?.[key] !== undefined;
}
