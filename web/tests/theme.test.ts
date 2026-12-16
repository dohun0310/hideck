import assert from 'node:assert/strict'
import test from 'node:test'
import {
  applyThemeClass,
  isDarkTheme,
  nextThemePreference,
  persistTheme,
  readStoredTheme,
  resolveStoredTheme,
  THEME_STORAGE_KEY
} from '../src/utils/theme'

test('stored theme defaults to the system and migrates old keys', () => {
  assert.equal(resolveStoredTheme(null), 'system')
  assert.equal(resolveStoredTheme('unknown'), 'system')
  assert.equal(resolveStoredTheme('light'), 'light')
  assert.equal(resolveStoredTheme('dark'), 'dark')
  assert.equal(resolveStoredTheme('navy-light'), 'light')
  assert.equal(resolveStoredTheme('navy-night'), 'dark')
  assert.equal(resolveStoredTheme('classic'), 'dark')
})

test('system preference follows the operating system', () => {
  assert.equal(isDarkTheme('system', true), true)
  assert.equal(isDarkTheme('system', false), false)
  assert.equal(isDarkTheme('light', true), false)
  assert.equal(isDarkTheme('dark', false), true)
})

test('header control cycles system, light, dark', () => {
  assert.equal(nextThemePreference('system'), 'light')
  assert.equal(nextThemePreference('light'), 'dark')
  assert.equal(nextThemePreference('dark'), 'system')
})

test('only the dark class is toggled on the root', () => {
  const classes = new Set<string>()
  const root = {
    classList: {
      toggle(name: string, force?: boolean) {
        if (force) classes.add(name)
        else classes.delete(name)
        return force ?? false
      }
    }
  }
  applyThemeClass(true, root)
  assert.deepEqual([...classes], ['dark'])
  applyThemeClass(false, root)
  assert.deepEqual([...classes], [])
})

test('system preference clears storage, explicit ones persist', () => {
  const store = new Map<string, string>()
  const storage = {
    setItem: (key: string, value: string) => void store.set(key, value),
    removeItem: (key: string) => void store.delete(key)
  }
  persistTheme('dark', storage)
  assert.equal(store.get(THEME_STORAGE_KEY), 'dark')
  persistTheme('system', storage)
  assert.equal(store.has(THEME_STORAGE_KEY), false)
  assert.equal(readStoredTheme({ getItem: () => 'navy-night' }), 'dark')
})
