export const THEME_STORAGE_KEY = 'theme'

export const THEME_PREFERENCES = ['system', 'light', 'dark'] as const

export type ThemePreference = (typeof THEME_PREFERENCES)[number]

export function isThemePreference(value: string | null | undefined): value is ThemePreference {
  return value === 'system' || value === 'light' || value === 'dark'
}

// Older builds stored navy-light, navy-night or classic; anything unknown
// falls back to following the operating system.
export function resolveStoredTheme(value: string | null | undefined): ThemePreference {
  if (isThemePreference(value)) return value
  if (value === 'navy-light') return 'light'
  if (value === 'navy-night' || value === 'classic') return 'dark'
  return 'system'
}

export function readStoredTheme(storage: Pick<Storage, 'getItem'> | null | undefined = defaultStorage()): ThemePreference {
  try {
    return resolveStoredTheme(storage?.getItem(THEME_STORAGE_KEY))
  } catch {
    return 'system'
  }
}

export function persistTheme(
  preference: ThemePreference,
  storage: Pick<Storage, 'setItem' | 'removeItem'> | null | undefined = defaultStorage()
): void {
  try {
    if (preference === 'system') storage?.removeItem(THEME_STORAGE_KEY)
    else storage?.setItem(THEME_STORAGE_KEY, preference)
  } catch {
    // Storage can be unavailable in hardened browser contexts.
  }
}

export function isDarkTheme(preference: ThemePreference, systemDark: boolean): boolean {
  return preference === 'dark' || (preference === 'system' && systemDark)
}

export function nextThemePreference(preference: ThemePreference): ThemePreference {
  const index = THEME_PREFERENCES.indexOf(preference)
  return THEME_PREFERENCES[(index + 1) % THEME_PREFERENCES.length]
}

export function applyThemeClass(
  dark: boolean,
  root: Pick<HTMLElement, 'classList'> | null | undefined = defaultRoot()
): void {
  root?.classList.toggle('dark', dark)
}

export function systemDarkQuery(): MediaQueryList | null {
  if (typeof window === 'undefined' || typeof window.matchMedia !== 'function') return null
  return window.matchMedia('(prefers-color-scheme: dark)')
}

function defaultStorage(): Storage | null {
  try {
    return typeof localStorage === 'undefined' ? null : localStorage
  } catch {
    return null
  }
}

function defaultRoot(): HTMLElement | null {
  return typeof document === 'undefined' ? null : document.documentElement
}
