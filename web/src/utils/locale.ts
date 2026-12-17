export const LOCALE_STORAGE_KEY = 'hideck_locale'

export const APP_LOCALES = ['ko', 'en'] as const

export type AppLocale = (typeof APP_LOCALES)[number]

export function isAppLocale(value: string | null | undefined): value is AppLocale {
  return value === 'ko' || value === 'en'
}

// BCP 47 tags such as ko-KR or en-US map onto the two shipped catalogs.
// Anything else, including the removed zh-CN catalog, falls back to the
// browser language and then to English.
export function resolveLocaleTag(value: string | null | undefined): AppLocale | null {
  if (!value) return null
  const primary = value.toLowerCase().split(/[-_]/)[0]
  if (primary === 'ko') return 'ko'
  if (primary === 'en') return 'en'
  return null
}

export function browserLocale(languages: readonly string[] | undefined = defaultLanguages()): AppLocale {
  for (const language of languages ?? []) {
    const resolved = resolveLocaleTag(language)
    if (resolved) return resolved
  }
  return 'en'
}

export function resolveStoredLocale(
  value: string | null | undefined,
  fallback: AppLocale = browserLocale()
): AppLocale {
  return resolveLocaleTag(value) ?? fallback
}

function defaultLanguages(): readonly string[] {
  if (typeof navigator === 'undefined') return []
  return navigator.languages?.length ? navigator.languages : [navigator.language]
}

function defaultStorage(): Storage | null {
  try {
    return typeof localStorage === 'undefined' ? null : localStorage
  } catch {
    return null
  }
}

export function readStoredLocale(storage: Pick<Storage, 'getItem'> | null | undefined = defaultStorage()): AppLocale {
  try {
    return resolveStoredLocale(storage?.getItem(LOCALE_STORAGE_KEY))
  } catch {
    return browserLocale()
  }
}

export function persistLocale(
  mode: AppLocale,
  storage: Pick<Storage, 'setItem'> | null | undefined = defaultStorage()
): void {
  try {
    storage?.setItem(LOCALE_STORAGE_KEY, mode)
  } catch {
    // Storage can be unavailable in hardened browser contexts.
  }
}

export function applyDocumentLocale(
  mode: AppLocale,
  root: Pick<HTMLElement, 'lang'> | null | undefined = typeof document === 'undefined' ? null : document.documentElement
): void {
  if (!root) return
  root.lang = mode
}

export function nextLocale(mode: AppLocale): AppLocale {
  return mode === 'en' ? 'ko' : 'en'
}

export function defaultPhoneCountryCode(locale: AppLocale): string {
  return locale === 'ko' ? '82' : '1'
}

// Intl formatters take a BCP 47 tag; ko-KR keeps 24-hour Korean dates.
export function intlLocale(mode: AppLocale): string {
  return mode === 'ko' ? 'ko-KR' : 'en-US'
}
