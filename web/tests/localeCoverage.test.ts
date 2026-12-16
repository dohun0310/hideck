import assert from 'node:assert/strict'
import { readdirSync, readFileSync } from 'node:fs'
import test from 'node:test'
import { en } from '../src/i18n/en.ts'
import { ko } from '../src/i18n/ko.ts'
import { featureMessages } from '../src/i18n/messages/index.ts'
import { setLocale, t } from '../src/i18n/index.ts'

test('translated messages preserve replacement text literally', () => {
  setLocale('en')
  assert.equal(t('calls.modeSwitch.softwareImsBlockedReason', { reason: 'API returned $&' }),
    'This SIM card does not support software IMS. API returned {reason}')
})

function flatten(tree: object, parent = ''): Map<string, string> {
  const entries = new Map<string, string>()
  for (const [name, value] of Object.entries(tree)) {
    const key = parent ? `${parent}.${name}` : name
    if (typeof value === 'string') entries.set(key, value)
    else if (value && typeof value === 'object') {
      for (const [child, message] of flatten(value, key)) entries.set(child, message)
    }
  }
  return entries
}

const english = flatten({ ...en, ...featureMessages.en })
const korean = flatten({ ...ko, ...featureMessages.ko })

function parameters(text: string): string[] {
  return [...new Set(Array.from(text.matchAll(/\{(\w+)\}/g), ([, name]) => name))].sort()
}

test('both catalogs keep the same interpolation parameters', () => {
  for (const [key, text] of english) {
    const translated = korean.get(key)
    if (!translated) assert.fail(`Missing Korean translation: ${key}`)
    assert.deepEqual(parameters(translated), parameters(text), key)
  }
})

function findLiteralKeys(dir: URL, unresolved: string[]): void {
  for (const entry of readdirSync(dir, { withFileTypes: true })) {
    if (entry.name === 'i18n') continue
    if (entry.isDirectory()) {
      findLiteralKeys(new URL(`${entry.name}/`, dir), unresolved)
      continue
    }
    if (!/\.(ts|vue)$/.test(entry.name)) continue
    const source = readFileSync(new URL(entry.name, dir), 'utf8')
    for (const [, , key] of source.matchAll(/\b(?:t|translate)\(\s*(['"])([A-Za-z][\w]*(?:\.[\w]+)+)\1/g)) {
      if (!english.get(key) || !korean.get(key)) unresolved.push(`${entry.name}: ${key}`)
    }
  }
}

test('literal translation calls resolve in both catalogs without locale fallback', () => {
  const unresolved: string[] = []
  findLiteralKeys(new URL('../src/', import.meta.url), unresolved)
  assert.deepEqual(unresolved, [])
})
