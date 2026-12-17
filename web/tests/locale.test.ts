import assert from 'node:assert/strict'
import test from 'node:test'
import {
  applyDocumentLocale,
  browserLocale,
  defaultPhoneCountryCode,
  intlLocale,
  isAppLocale,
  nextLocale,
  resolveStoredLocale
} from '../src/utils/locale.ts'
import { en } from '../src/i18n/en.ts'
import { ko } from '../src/i18n/ko.ts'
import { featureMessages } from '../src/i18n/messages/index.ts'

test('resolveStoredLocale keeps ko and en and falls back for anything else', () => {
  assert.equal(resolveStoredLocale('ko', 'en'), 'ko')
  assert.equal(resolveStoredLocale('ko-KR', 'en'), 'ko')
  assert.equal(resolveStoredLocale('en-US', 'ko'), 'en')
  assert.equal(resolveStoredLocale('zh-CN', 'ko'), 'ko')
  assert.equal(resolveStoredLocale(null, 'en'), 'en')
  assert.equal(isAppLocale('ko'), true)
  assert.equal(isAppLocale('zh-CN'), false)
})

test('browser language picks the first supported tag, then English', () => {
  assert.equal(browserLocale(['ko-KR', 'en-US']), 'ko')
  assert.equal(browserLocale(['ja-JP', 'en-GB']), 'en')
  assert.equal(browserLocale(['zh-CN']), 'en')
  assert.equal(browserLocale([]), 'en')
})

test('locale toggles between Korean and English', () => {
  assert.equal(nextLocale('ko'), 'en')
  assert.equal(nextLocale('en'), 'ko')
  assert.equal(intlLocale('ko'), 'ko-KR')
  assert.equal(intlLocale('en'), 'en-US')
})

test('the default phone country code follows the interface language', () => {
  assert.equal(defaultPhoneCountryCode('ko'), '82')
  assert.equal(defaultPhoneCountryCode('en'), '1')
})

function walk(left: unknown, right: unknown, path: string) {
  if (typeof left === 'string') {
    assert.equal(typeof right, 'string', path)
    assert.ok(String(right).length > 0, path)
    return
  }
  assert.equal(typeof right, 'object', path)
  for (const key of Object.keys(left as object)) {
    walk((left as Record<string, unknown>)[key], (right as Record<string, unknown>)[key], path ? `${path}.${key}` : key)
  }
}

test('english catalogs cover every Korean key', () => {
  walk(ko, en, '')
  walk(featureMessages.ko, featureMessages.en, '')
})

test('korean catalogs cover every English key', () => {
  walk(en, ko, '')
  walk(featureMessages.en, featureMessages.ko, '')
})

test('feature namespaces do not shadow the core catalog', () => {
  for (const namespace of Object.keys(featureMessages.ko)) {
    assert.equal(namespace in ko, false, namespace)
  }
})

test('applyDocumentLocale sets html lang', () => {
  const root = { lang: '' }
  applyDocumentLocale('en', root)
  assert.equal(root.lang, 'en')
  applyDocumentLocale('ko', root)
  assert.equal(root.lang, 'ko')
})
