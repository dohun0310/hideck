import assert from 'node:assert/strict'
import test from 'node:test'
import { setLocale } from '../src/i18n/index.ts'
import { phoneIdentityCountry, phoneIdentitySubtitle } from '../src/utils/phoneIdentityPresentation.ts'

const ukMobile = {
  subtitle: 'EE · United Kingdom',
  carrier: 'EE',
  country: 'United Kingdom',
  country_code: 'GB',
  kind: 'mobile'
}

const hanText = /\p{Script=Han}/u

test('country names follow the UI language through the ISO code', () => {
  setLocale('ko')
  assert.equal(phoneIdentityCountry(ukMobile), '영국')
  assert.equal(phoneIdentitySubtitle(ukMobile), 'EE · 영국')
  setLocale('en')
  assert.equal(phoneIdentityCountry(ukMobile), 'United Kingdom')
  assert.equal(phoneIdentitySubtitle(ukMobile), 'EE · United Kingdom')
})

test('non-geographic calling codes use localized labels', () => {
  const tollFree = { subtitle: 'International toll-free', country: 'International toll-free', non_geo: 'toll_free', kind: 'service' }
  setLocale('ko')
  assert.equal(phoneIdentitySubtitle(tollFree), '국제 수신자 부담 전화')
  setLocale('en')
  assert.equal(phoneIdentitySubtitle(tollFree), 'International toll-free')
})

test('built-in service and landline labels are localized and deduplicated', () => {
  setLocale('ko')
  const service = {
    subtitle: 'China Mobile · Customer service', carrier: 'China Mobile', region: 'Customer service',
    country: 'China', country_code: 'CN', kind: 'service'
  }
  assert.equal(phoneIdentitySubtitle(service), 'China Mobile · 고객센터 · 중국')
  const mobileWithoutArea = {
    subtitle: 'China Unicom · China', carrier: 'China Unicom', region: 'China',
    country: 'China', country_code: 'CN', kind: 'mobile'
  }
  assert.equal(phoneIdentitySubtitle(mobileWithoutArea), 'China Unicom · 중국')
  const landline = {
    subtitle: 'Beijing · China', carrier: 'Landline', region: 'Beijing',
    country: 'China', country_code: 'CN', kind: 'landline'
  }
  assert.equal(phoneIdentitySubtitle(landline), '유선 전화 · Beijing · 중국')
  setLocale('en')
})

test('identities without structured country data keep the server subtitle', () => {
  setLocale('ko')
  assert.equal(phoneIdentitySubtitle({ subtitle: 'Legacy text', country: 'Legacy' }), 'Legacy text')
  assert.equal(phoneIdentitySubtitle(undefined), '')
  assert.equal(phoneIdentityCountry({ country: 'Somewhere', country_code: 'not-iso' }), 'Somewhere')
  setLocale('en')
})

test('localized subtitles never contain Han text for supported locales', () => {
  for (const locale of ['ko', 'en'] as const) {
    setLocale(locale)
    for (const code of ['GB', 'KR', 'US', 'CN', 'HK', 'TW', 'JP']) {
      assert.doesNotMatch(phoneIdentitySubtitle({ country: code, country_code: code }), hanText)
    }
  }
  setLocale('en')
})
