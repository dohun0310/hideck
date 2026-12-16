import { computed, ref } from 'vue'
import {
  applyThemeClass,
  isDarkTheme,
  nextThemePreference,
  persistTheme,
  readStoredTheme,
  systemDarkQuery,
  type ThemePreference
} from '../utils/theme'

const preference = ref<ThemePreference>(readStoredTheme())
const query = systemDarkQuery()
const systemDark = ref(query?.matches ?? false)

query?.addEventListener('change', (event) => {
  systemDark.value = event.matches
  applyThemeClass(isDarkTheme(preference.value, systemDark.value))
})

applyThemeClass(isDarkTheme(preference.value, systemDark.value))

export function useTheme() {
  const isDark = computed(() => isDarkTheme(preference.value, systemDark.value))

  function setPreference(next: ThemePreference) {
    preference.value = next
    persistTheme(next)
    applyThemeClass(isDarkTheme(next, systemDark.value))
  }

  function cycleTheme() {
    setPreference(nextThemePreference(preference.value))
  }

  return {
    preference,
    isDark,
    setPreference,
    cycleTheme
  }
}
