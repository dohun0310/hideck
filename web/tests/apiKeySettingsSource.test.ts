import assert from 'node:assert/strict'
import { readFile } from 'node:fs/promises'
import test from 'node:test'

const source = (path: string) => readFile(new URL(path, import.meta.url), 'utf8')
const [settings, component, service] = await Promise.all([
  source('../src/views/Settings.vue'),
  source('../src/components/settings/ApiKeySettings.vue'),
  source('../src/services/apiKeys.ts')
])

test('the security section issues, revokes and deletes REST API keys like MCP tokens', () => {
  const security = settings.slice(settings.indexOf('id="password-settings"'), settings.indexOf('id="system-settings"'))
  assert.match(security, /<TwoFactorSettings \/>[\s\S]*<ApiKeySettings \/>/)
  const system = settings.slice(settings.indexOf('id="system-settings"'), settings.indexOf('id="mcp-settings"'))
  assert.doesNotMatch(system, /ApiKeySettings/)
  assert.match(service, /api\.get<\{ keys: ApiKey\[\] \}>\('\/api-keys'\)/)
  assert.match(service, /api\.post<\{ key: ApiKey; secret: string \}>\('\/api-keys', \{ name \}\)/)
  assert.match(service, /async revoke\(id: string\) \{ await api\.delete\(`\/api-keys\/\$\{encodeURIComponent\(id\)\}`\) \}/)
  assert.match(service, /async remove\(id: string\) \{ await api\.delete\(`\/api-keys\/\$\{encodeURIComponent\(id\)\}\/record`\) \}/)
})

test('the plaintext key is shown once and cleared as soon as the dialog starts closing', () => {
  assert.match(component, /secret\.value = created\.secret/)
  // @closed waits for the leave transition, which can stall; clear on @close instead.
  assert.match(component, /@close="secret = ''"/)
  assert.doesNotMatch(component, /@closed=/)
  assert.match(component, /Authorization: Bearer/)
  assert.doesNotMatch(component, /X-API-Key|localStorage|sessionStorage/)
})

test('revoking keeps the key listed as revoked', () => {
  assert.match(component, /apiKeyService\.revoke\(id\)[\s\S]*?item\.id === id \? \{ \.\.\.item, revoked_at: new Date\(\)\.toISOString\(\) \} : item/)
  assert.match(component, /<el-button v-if="!key\.revoked_at"[^>]*@click="revoke\(key\.id\)"/)
})

test('deleting asks for confirmation for active and revoked keys, then removes the record', () => {
  assert.match(component, /key\.revoked_at\s*\? t\('settingsIntegrations\.apiKeys\.deleteRevokedConfirm'[\s\S]*?: t\('settingsIntegrations\.apiKeys\.deleteActiveConfirm'/)
  assert.match(component, /ElMessageBox\.confirm\([\s\S]*?apiKeyService\.remove\(key\.id\)/)
  assert.match(component, /keys\.value = keys\.value\.filter\(item => item\.id !== key\.id\)/)
})
