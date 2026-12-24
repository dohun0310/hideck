import assert from 'node:assert/strict'
import { readFile } from 'node:fs/promises'
import test from 'node:test'

const utServices = await readFile(
  new URL('../src/views/UtServices.vue', import.meta.url),
  'utf8'
)
const shell = await readFile(
  new URL('../src/layouts/AuthenticatedShell.vue', import.meta.url),
  'utf8'
)
const router = await readFile(
  new URL('../src/router/index.ts', import.meta.url),
  'utf8'
)

test('Ut services reads callService payloads from data, not value', () => {
  assert.match(utServices, /result\.data\.devices/)
  assert.match(utServices, /applyDoc\(result\.data\)/)
  assert.doesNotMatch(utServices, /result\.value/)
})

test('Ut services uses the operational workspace, kit controls, and error surface', () => {
  assert.match(utServices, /<PageHeader :title="t\('ut.title'\)"/)
  assert.match(utServices, /class="ut-workspace"/)
  assert.match(utServices, /<ErrorState/)
  assert.match(utServices, /:title="t\('messaging\.ut\.unavailable'\)"/)
  assert.match(utServices, /<Select v-model="deviceId"/)
  assert.match(utServices, /<SelectTrigger id="ut-device"/)
  assert.match(utServices, /<Switch /)
  assert.match(utServices, /<Input\s/)
  assert.match(utServices, /<Button class="ut-action"/)
  assert.doesNotMatch(utServices, /<el-|element-plus/)
  assert.match(utServices, /createLatestRequestGate/)
  assert.doesNotMatch(utServices, /补充业务/)
  assert.doesNotMatch(utServices, /<select |<input type="checkbox"|class="ut-btn"|class="ut-card"/)
})

test('sidebar hides 呼叫设置 until Ut/XCAP is reachable', () => {
  assert.doesNotMatch(shell, /index: '\/ut', label: '呼叫设置'/)
  assert.doesNotMatch(shell, /补充业务/)
  assert.match(router, /path: '\/ut'[\s\S]*?redirect: '\/'/)
})

test('Ut services only lists software IMS WiFi calling devices', () => {
  assert.match(utServices, /deviceSupportsUt/)
  assert.match(utServices, /'messaging\.ut\.noWifiCallingDevices'/)
  assert.match(utServices, /all\.filter\(deviceSupportsUt\)/)
})

test('Ut form sections preserve touch targets and semantic tokens', () => {
  assert.match(utServices, /\.ut-setting-row \{[^}]*min-height: 56px/)
  assert.match(utServices, /\.ut-switch::after \{[^}]*min-width: 44px;[^}]*min-height: 44px/)
  assert.doesNotMatch(utServices, /@keyframes|animation:/)
  assert.match(utServices, /var\(--ui-text\)/)
  assert.match(utServices, /var\(--ui-border\)/)
})
