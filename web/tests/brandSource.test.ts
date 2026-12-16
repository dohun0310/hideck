import assert from 'node:assert/strict'
import { readFile } from 'node:fs/promises'
import test from 'node:test'

async function source(path: string) {
  return readFile(new URL(path, import.meta.url), 'utf8')
}

test('production Vue surfaces present the HiDeck brand consistently', async () => {
  const [app, shell, login, loading, header, commands, automation, settings, atConsole, koCatalog, commandCatalog] = await Promise.all([
    source('../src/App.vue'),
    source('../src/layouts/AuthenticatedShell.vue'),
    source('../src/views/Login.vue'),
    source('../src/components/LoadingScreen.vue'),
    source('../src/components/PageHeader.vue'),
    source('../src/components/commands/CommandChat.vue'),
    source('../src/views/AutomaticTasks.vue'),
    source('../src/views/Settings.vue'),
    source('../src/components/DeviceAtTab.vue'),
    source('../src/i18n/ko.ts'),
    source('../src/i18n/messages/commandCenter.ts')
  ])
  const visibleSources = [app, shell, login, loading, header, commands, automation, settings, atConsole]

  for (const content of visibleSources) {
    assert.doesNotMatch(content, /VoHive|VOHIVE/)
  }
  assert.match(shell, /sidebar-brand-icon">H</)
  assert.match(shell, /sidebar-brand-title">HiDeck</)
  assert.match(shell, /topbar-product">HIDECK</)
  assert.match(login, /identity-mark">H</)
  assert.match(login, /t\('login\.title'\)/)
  assert.match(koCatalog, /login:\s*\{[\s\S]*?title:\s*'HiDeck 로그인'/)
  assert.match(app, /t\('disclaimer\.title'\)/)
  assert.match(app, /<el-input[\s\S]*?v-model="confirmText"/)
  assert.match(app, /<el-button[\s\S]*?rejectDisclaimer/)
  assert.doesNotMatch(app, /<input[\s\S]*?v-model="confirmText"/)
  assert.match(koCatalog, /disclaimer:\s*\{[\s\S]*?title:\s*'HiDeck 최종 사용자 라이선스 및 면책 고지'/)
  assert.match(commands, /t\('commandCenter\.chat\.title'\)/)
  assert.match(commandCatalog, /chat:\s*\{\s*title: 'HiDeck 명령 세션'/)
  assert.match(commandCatalog, /chat:\s*\{\s*title: 'HiDeck command session'/)
  assert.match(settings, /title="HiDeck Gateway"/)
})

test('frontend integration identifiers use the HiDeck namespace', async () => {
  const [app, systemService, websheet, sensitive, phoneSession, settingsStore] = await Promise.all([
    source('../src/App.vue'),
    source('../src/services/system.ts'),
    source('../src/components/CarrierWebsheetDialog.vue'),
    source('../src/composables/useSensitiveVisibility.ts'),
    source('../src/services/phone-session.ts'),
    source('../src/stores/settings.ts')
  ])

  assert.doesNotMatch(app, /disclaimer_agreed_at|shouldShowDisclaimer/)
  assert.match(app, /getDisclaimerStatus/)
  assert.match(systemService, /put<DisclaimerStatus>\('\/settings\/disclaimer'/)
  assert.match(websheet, /hideck-websheet-callback/)
  assert.match(websheet, /hideck-websheet-complete/)
  assert.match(websheet, /hideck-websheet/)
  assert.match(sensitive, /hideck_show_sensitive/)
  assert.match(phoneSession, /hideck_phone_control/)
  assert.match(settingsStore, /x-hideck-signature/)
  assert.doesNotMatch([app, systemService, websheet, sensitive, phoneSession, settingsStore].join('\n'), /vohive/i)
})