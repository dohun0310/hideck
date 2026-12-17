import assert from 'node:assert/strict'
import { readFile } from 'node:fs/promises'
import test from 'node:test'

const source = (path: string) => readFile(new URL(path, import.meta.url), 'utf8')
const [login, auth, settings, twoFactor, service] = await Promise.all([
  source('../src/views/Login.vue'),
  source('../src/stores/auth.ts'),
  source('../src/views/Settings.vue'),
  source('../src/components/settings/TwoFactorSettings.vue'),
  source('../src/services/system.ts')
])

test('login asks for an authenticator code only after the server requires it', () => {
  assert.match(auth, /\/auth\/login', \{ username, password, totp_code: totpCode \}/)
  assert.match(login, /result\.code === 'totp_required'/)
  assert.match(login, /<div v-if="totpRequired" class="login-field">/)
  assert.match(login, /autocomplete="one-time-code"/)
})

test('settings enrolls with a QR code and replaces the session token on change', () => {
  assert.match(settings, /<TwoFactorSettings \/>/)
  assert.match(twoFactor, /<QrcodeVue :value="setup\.provisioning_uri"/)
  assert.match(twoFactor, /auth\.applyToken\(change\.token\)/)
  for (const path of ['/settings/two-factor', '/settings/two-factor/setup', '/settings/two-factor/enable', '/settings/two-factor/disable']) {
    assert.ok(service.includes(`'${path}'`), path)
  }
  assert.match(auth, /url === '\/settings\/two-factor\/disable'/)
})

test('system settings drop the upstream version check and link the fork', () => {
  assert.doesNotMatch(settings, /checkUpdate|settingsMain\.system\.version/)
  assert.match(settings, /value="https:\/\/github\.com\/dohun0310\/hideck"/)
})
