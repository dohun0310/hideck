import assert from 'node:assert/strict'
import { readFile } from 'node:fs/promises'
import test from 'node:test'

const source = (path: string) => readFile(new URL(path, import.meta.url), 'utf8')
const [settings, component, service] = await Promise.all([
  source('../src/views/Settings.vue'),
  source('../src/components/settings/ApiKeySettings.vue'),
  source('../src/services/apiKeys.ts')
])

test('system settings issue and revoke REST API keys', () => {
  const system = settings.slice(settings.indexOf('id="system-settings"'), settings.indexOf('id="mcp-settings"'))
  assert.match(system, /<ApiKeySettings \/>/)
  assert.match(service, /api\.get<\{ keys: ApiKey\[\] \}>\('\/api-keys'\)/)
  assert.match(service, /api\.post<\{ key: ApiKey; secret: string \}>\('\/api-keys', \{ name \}\)/)
  assert.match(service, /api\.delete\(`\/api-keys\/\$\{encodeURIComponent\(id\)\}`\)/)
})

test('the plaintext key is shown once and cleared as soon as the dialog starts closing', () => {
  assert.match(component, /secret\.value = created\.secret/)
  // @closed waits for the leave transition, which can stall; clear on @close instead.
  assert.match(component, /@close="secret = ''"/)
  assert.doesNotMatch(component, /@closed=/)
  assert.match(component, /X-API-Key/)
  assert.doesNotMatch(component, /localStorage|sessionStorage/)
})

test('revoking asks for confirmation first', () => {
  assert.match(component, /ElMessageBox\.confirm\([\s\S]*?\)\s*[\s\S]*?apiKeyService\.revoke\(/)
})
