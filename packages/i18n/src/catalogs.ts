export const LOCALES = ["en", "vi"] as const;
export type Locale = (typeof LOCALES)[number];
export const DEFAULT_LOCALE: Locale = "en";

export const en = {
  "common.ok": "OK",
  "common.cancel": "Cancel",
  "room.empty": "No messages yet",
  "room.greeting": "Hello, {{name}}",
  "settings.title": "System settings",
} as const;

export type TranslationKey = keyof typeof en;
export type TranslationParams = Record<string, string | number>;
export type Catalog = Partial<Record<TranslationKey, string>>;

// Skeleton catalog: shipped keys are translated, the rest falls back to en.
export const vi: Catalog = {
  "common.ok": "Đồng ý",
  "common.cancel": "Hủy",
};

export const catalogs: Record<Locale, Catalog> = { en, vi };
