import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import test from 'node:test'

function source(relativePath: string): string {
  return readFileSync(new URL(relativePath, import.meta.url), 'utf8')
}

const dashboard = source('../src/views/Dashboard.vue')
const globalStyles = source('../src/style.css')
const proxy = source('../src/views/Proxy.vue')
const automation = source('../src/views/AutomaticTasks.vue')
const sms = source('../src/views/Sms.vue')
const commands = source('../src/views/Commands.vue')
const phone = source('../src/views/Phone.vue')
const phoneHistory = source('../src/components/PhoneCallHistory.vue')
const logs = source('../src/views/Logs.vue')
const settings = source('../src/views/Settings.vue')
const utServices = source('../src/views/UtServices.vue')
const proxyMode = source('../src/components/proxy/ProxyModeSwitch.vue')
const proxyInventory = source('../src/components/proxy/ProxyInventoryShell.vue')
const ruleEditor = source('../src/components/commands/RuleEditorDrawer.vue')
const taskList = source('../src/components/automation/AutomaticTaskList.vue')
const taskDetail = source('../src/components/automation/AutomaticTaskDetail.vue')

test('secondary operations use the app canvas instead of a workspace card', () => {
  for (const view of [proxy, commands, automation, logs, settings, utServices]) {
    assert.doesNotMatch(view, /ui-workspace-glow|WorkspaceStage|backdrop-filter/)
  }
})

test('communications workspaces avoid decorative card wrappers', () => {
  assert.match(sms, /class="sms-workspace"/)
  assert.match(phone, /class="phone-console" aria-labelledby="phone-console-title"/)
  for (const view of [sms, phone]) {
    assert.doesNotMatch(view, /ui-workspace-glow|WorkspaceStage|backdrop-filter/)
  }
})

test('continuous workspace content does not repeat the outer card layer', () => {
  assert.doesNotMatch(proxyMode, /class="proxy-mode-switch ui-card"/)
  assert.doesNotMatch(proxyInventory, /class="proxy-inventory ui-card"/)
  assert.doesNotMatch(taskList, /class="task-list-region ui-card"/)
  assert.doesNotMatch(taskDetail, /class="task-detail ui-card"/)
  assert.doesNotMatch(phone, /class="phone-console ui-panel"/)
  assert.doesNotMatch(phoneHistory, /class="history-panel ui-panel"/)
  assert.doesNotMatch(logs, /class="logs-control-rail ui-card"/)
  assert.doesNotMatch(logs, /class="log-frame ui-card/)
  assert.doesNotMatch(settings, /class="settings-security-card ui-card/)
  assert.doesNotMatch(settings, /class="settings-system-card ui-card/)
  assert.doesNotMatch(settings, /class="notify-card ui-card/)
  assert.doesNotMatch(utServices, /class="ut-panel ui-card/)
})

test('the legacy workspace wrapper is retained without a decorative layer', () => {
  assert.match(globalStyles, /\.ui-workspace-glow\s*\{[^}]*position: relative;/s)
  assert.doesNotMatch(globalStyles, /\.ui-workspace-glow::(?:before|after)/)
})

test('SMS panes use a shared themed surface separated by a border', () => {
  assert.match(sms, /\.sms-workspace\s*\{[^}]*background: var\(--ui-surface\);/)
  assert.match(sms, /\.sms-navigation\s*\{[^}]*border-inline-end: 1px solid var\(--ui-border\);/)
  assert.doesNotMatch(sms, /\.(?:sms-conversation-pane|sms-navigation)\s*\{[^}]*background:/)
})

test('route-specific shells do not hardcode their own app canvas backgrounds', () => {
  assert.doesNotMatch(sms, /\.sms-page\s*\{[^}]*background:/s)
  assert.doesNotMatch(commands, /\.commands-page\s*\{[^}]*background:/s)
  assert.match(ruleEditor, /\.command-rule-drawer\) \{[^}]*background: var\(--ui-surface\);/)
})

test('dashboard remains outside this background-alignment change', () => {
  assert.match(dashboard, /class="app-page dashboard-page"/)
})
