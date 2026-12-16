import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import test from 'node:test'
import { locale, setLocale, t } from '../src/i18n/index.ts'
import { utService } from '../src/services/ut.ts'

for (const [file, namespace] of [
  ['views/Logs.vue', 'messaging.logs'],
  ['views/UtServices.vue', 'messaging.ut'],
  ['components/DebugPanel.vue', 'messaging.debug']
]) {
  test(`${file} uses localizable UI copy`, () => {
    const source = readFileSync(new URL(`../src/${file}`, import.meta.url), 'utf8')
      .replace(/^\s*\/\/.*$/gm, '')
    assert.deepEqual(source.match(/\p{Script=Han}+/gu) ?? [], [], 'Untranslated copy')
    const keys = Array.from(source.matchAll(/'((?:common|ut|messaging)\.[\w.]+)'/g), ([, key]) => key!)
    assert.ok(keys.some((key) => key.startsWith(`${namespace}.`)))

    const previous = locale.value
    try {
      for (const language of ['en', 'ko'] as const) {
        setLocale(language)
        for (const key of keys) assert.notEqual(t(key), key)
      }
    } finally {
      setLocale(previous)
    }
  })
}

test('UT request fallback follows the active locale without replacing backend errors', () => {
  const previous = locale.value
  try {
    setLocale('en')
    assert.equal(utService.message(null), 'Call settings request failed')
    setLocale('ko')
    assert.equal(utService.message(null), '통화 설정 요청에 실패했습니다')
    assert.equal(utService.message({ message: 'Network rejected the ETag' }), 'Network rejected the ETag')
  } finally {
    setLocale(previous)
  }
})
