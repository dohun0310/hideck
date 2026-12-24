import assert from 'node:assert/strict'
import { readFile } from 'node:fs/promises'
import test from 'node:test'

const source = (path: string) => readFile(new URL(path, import.meta.url), 'utf8')
const [settings, component, service, messages] = await Promise.all([
  source('../src/views/Settings.vue'),
  source('../src/components/settings/RestApiSettings.vue'),
  source('../src/services/apiKeys.ts'),
  source('../src/i18n/messages/settingsIntegrations.ts')
])
const between = (text: string, start: string, end: string) => text.slice(text.indexOf(start), text.indexOf(end))

test('API docs and keys share one menu next to the MCP integration', () => {
  assert.match(settings, /\{ id: 'api-settings', title: 'settingsIntegrations\.restApi\.title' \},\s*\{ id: 'mcp-settings'/)
  const section = between(settings, 'id="api-settings"', 'id="mcp-settings"')
  assert.match(section, /<RestApiSettings :docs-url="systemInfo\.docs\?\.swagger_ui \|\| ''" \/>/)
  const others = settings.replace(section, '')
  assert.doesNotMatch(others, /ApiKeySettings|RestApiSettings :|openAPIDocs|settingsMain\.system\.apiDocs/)
  assert.match(component, /window\.open\(props\.docsUrl, '_blank', 'noopener,noreferrer'\)/)
})

test('the menu has an on/off switch like the MCP integration', () => {
  assert.match(component, /<Switch :model-value="enabled" :loading="saving" :disabled="loading \|\| saving"[^>]*@update:model-value="toggle" \/>/)
  assert.match(service, /async settings\(\) \{ return \(await api\.get<RestApiSettings>\('\/settings\/rest-api'\)\)\.data \}/)
  assert.match(service, /async configure\(enabled: boolean\) \{ return \(await api\.put<RestApiSettings>\('\/settings\/rest-api', \{ enabled \}\)\)\.data \}/)
})

test('the key name is labelled required like the MCP token name', () => {
  assert.match(component, /\{\{ t\('settingsIntegrations\.restApi\.keyName'\) \}\} <span class="api-required">\{\{ t\('settingsIntegrations\.restApi\.required'\) \}\}<\/span><\/label>/)
  assert.match(messages, /restApi: \{[\s\S]*?required: '\(필수\)'/)
  assert.match(messages, /restApi: \{[\s\S]*?required: '\(required\)'/)
})

test('keys can be issued, revoked and deleted', () => {
  assert.match(service, /api\.post<\{ key: ApiKey; secret: string \}>\('\/api-keys', \{ name \}\)/)
  assert.match(service, /async revoke\(id: string\) \{ await api\.delete\(`\/api-keys\/\$\{encodeURIComponent\(id\)\}`\) \}/)
  assert.match(service, /async remove\(id: string\) \{ await api\.delete\(`\/api-keys\/\$\{encodeURIComponent\(id\)\}\/record`\) \}/)
  assert.match(component, /<Button v-if="!key\.revoked_at"[^>]*@click="revoke\(key\.id\)"/)
  assert.match(component, /key\.revoked_at\s*\? t\('settingsIntegrations\.restApi\.deleteRevokedConfirm'[\s\S]*?: t\('settingsIntegrations\.restApi\.deleteActiveConfirm'/)
  assert.match(component, /keys\.value = keys\.value\.filter\(item => item\.id !== key\.id\)/)
})

test('the plaintext key is shown once and cleared as soon as the dialog starts closing', () => {
  assert.match(component, /secret\.value = created\.secret/)
  // @closed waits for the leave transition, which can stall; clear when the open state turns false instead.
  assert.match(component, /@update:open="open => \{ if \(!open\) secret = '' \}"/)
  assert.doesNotMatch(component, /@closed=/)
  assert.match(component, /Authorization: Bearer/)
  assert.doesNotMatch(component, /X-API-Key|localStorage|sessionStorage/)
})
