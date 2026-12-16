import assert from 'node:assert/strict'
import { readdirSync, readFileSync } from 'node:fs'
import { join } from 'node:path'
import test from 'node:test'

function source(relativePath: string): string {
  return readFileSync(new URL(relativePath, import.meta.url), 'utf8')
}

const globalStyles = source('../src/style.css')
const app = source('../src/App.vue')
const switchDark = source('../src/components/SwitchDark.vue')
const settings = source('../src/views/Settings.vue')
const shell = source('../src/layouts/AuthenticatedShell.vue')
const unauth = source('../src/layouts/UnauthenticatedShell.vue')
const themeUtil = source('../src/utils/theme.ts')
const themeComposable = source('../src/composables/useTheme.ts')
const indexHtml = source('../index.html')

test('light tokens follow the d3h1 design system', () => {
  const rootBlock = globalStyles.match(/:root \{[\s\S]*?\n\}/)?.[0] || ''
  assert.match(rootBlock, /font-family: "Pretendard Variable", Pretendard/)
  assert.match(rootBlock, /--ui-bg: #FFFFFF;/)
  assert.match(rootBlock, /--ui-text: #151515;/)
  assert.match(rootBlock, /--ui-muted: var\(--ds-gray-600\);/)
  assert.match(rootBlock, /--ui-border: var\(--ds-gray-100\);/)
  assert.match(rootBlock, /--ui-accent: var\(--ds-purple-600\);/)
  assert.match(rootBlock, /--ui-primary-solid: var\(--ds-gray-900\);/)
  assert.match(rootBlock, /--ui-radius-md: 8px;/)
  assert.match(rootBlock, /--ui-shadow-sm: none;/)
  assert.match(rootBlock, /--el-color-primary: var\(--ds-gray-900\);/)
  assert.match(rootBlock, /--el-border-radius-base: 8px;/)
})

test('dark tokens use the #151515 background and a readable accent primary', () => {
  const darkBlock = globalStyles.match(/html\.dark \{[\s\S]*?\n\}/)?.[0] || ''
  assert.match(darkBlock, /color-scheme: dark;/)
  assert.match(darkBlock, /--ui-bg: #151515;/)
  assert.match(darkBlock, /--ui-text: #FFFFFF;/)
  assert.match(darkBlock, /--ui-primary-solid: #FFFFFF;/)
  assert.match(darkBlock, /--ui-accent: var\(--ds-purple-400\);/)
  // Element Plus fills active radio buttons and switches with this color and
  // draws white labels on it, so it must not be white in dark mode.
  assert.match(darkBlock, /--el-color-primary: var\(--ds-purple-400\);/)
  assert.doesNotMatch(globalStyles, /html\.classic/)
})

test('primary buttons use the solid token and 8px radius', () => {
  assert.match(globalStyles, /\.el-button \{[\s\S]*border-radius: var\(--ui-radius-md\);/)
  assert.match(globalStyles, /\.el-button--primary:not\(\.is-plain\):not\(\.is-text\):not\(\.is-link\) \{[\s\S]*var\(--ui-primary-solid\)/)
  assert.match(globalStyles, /\.el-input__wrapper,\s*\.el-select__wrapper,\s*\.el-input-number,\s*\.el-date-editor \{\s*border-radius: var\(--ui-radius-input\) !important;/)
  assert.match(globalStyles, /\.el-menu-item\.is-active \{[\s\S]*var\(--ui-selected\)/)
  assert.match(shell, /--sidebar-menu-active-bg: var\(--ui-selected\);/)
})

test('floating controls draw one themed popper shell without nested panel borders', () => {
  assert.match(globalStyles, /\.el-select__popper\.el-popper,\s*\.el-dropdown__popper\.el-popper,\s*\.el-picker__popper\.el-popper \{[\s\S]*border-radius: var\(--ui-radius-sm\);/)
  assert.match(globalStyles, /\.el-select__popper \.el-select-dropdown,\s*\.el-dropdown__popper \.el-dropdown-menu,\s*\.el-picker__popper > \.el-picker-panel \{[\s\S]*border: 0;[\s\S]*background: transparent;/)
  assert.match(globalStyles, /\.el-dropdown__popper\.el-popper \.el-popper__arrow::before/)
  assert.match(globalStyles, /\.el-picker__popper\.el-popper \.el-popper__arrow::before/)
})

test('header control cycles system, light and dark from the shared composable', () => {
  assert.doesNotMatch(app, /useTheme/)
  assert.match(switchDark, /const \{ preference, cycleTheme \} = useTheme\(\)/)
  assert.match(switchDark, /@click="cycleTheme"/)
  assert.match(themeComposable, /addEventListener\('change'/)
  assert.match(themeUtil, /prefers-color-scheme: dark/)
  assert.match(shell, /<SwitchDark \/>/)
  assert.match(unauth, /<SwitchDark \/>/)
})

test('settings offers the same three theme preferences', () => {
  assert.match(settings, /THEME_PREFERENCES\.map/)
  assert.match(settings, /setThemePreference\(value as ThemePreference\)/)
  assert.doesNotMatch(settings, /classic/i)
})

test('boot script follows the system scheme before Vue mounts', () => {
  assert.match(indexHtml, /prefers-color-scheme: dark/)
  assert.match(indexHtml, /\(!theme \|\| theme === 'system'\) && prefersDark/)
  assert.match(indexHtml, /background: #151515;/)
  assert.doesNotMatch(indexHtml, /classic \{/)
})

test('vue and class helpers no longer use generic Tailwind gray palette classes', () => {
  const leftover = /\b(?:text|bg|border|divide|placeholder|ring|from|to|via)-gray-\d{2,3}\b|\bdark:text-white\b|\bdark:border-white\/|\bdark:bg-white\/|\bdark:text-gray-|\bdark:bg-gray-|\bdark:border-gray-|\bdark:divide-white|\bhover:bg-gray-/
  const srcRoot = new URL('../src/', import.meta.url)
  const hits: string[] = []

  function walk(dir: URL) {
    for (const entry of readdirSync(dir, { withFileTypes: true })) {
      const url = new URL(entry.name + (entry.isDirectory() ? '/' : ''), dir)
      if (entry.isDirectory()) {
        walk(url)
        continue
      }
      if (!/\.(vue|ts|css)$/.test(entry.name)) continue
      const text = readFileSync(url, 'utf8')
      if (leftover.test(text)) hits.push(join('src', decodeURIComponent(url.pathname.slice(srcRoot.pathname.length))))
    }
  }

  walk(srcRoot)
  assert.deepEqual(hits, [])
})

test('dashboard devices phone proxy commands and tasks use defined text tokens', () => {
  const files = [
    '../src/views/Dashboard.vue',
    '../src/views/Devices.vue',
    '../src/views/Phone.vue',
    '../src/styles/phone.css',
    '../src/views/Proxy.vue',
    '../src/views/Commands.vue',
    '../src/views/AutomaticTasks.vue',
    '../src/components/PhoneCallHistory.vue',
    '../src/components/commands/CommandChat.vue',
    '../src/components/commands/CommandTimeline.vue',
    '../src/components/commands/BalancePanel.vue',
    '../src/components/automation/AutomaticTaskList.vue'
  ]
  for (const path of files) {
    const text = source(path)
    assert.doesNotMatch(text, /\b(?:text|bg|border)-gray-\d{2,3}\b/, path)
    assert.doesNotMatch(text, /--ui-text-subtle/, path)
  }

  const dashboard = source('../src/views/Dashboard.vue')
  assert.doesNotMatch(dashboard, /WorkspacePreviewCard|信号日历|选择模组/)
  const phoneCss = source('../src/styles/phone.css')
  const history = source('../src/components/PhoneCallHistory.vue')
  const tasks = source('../src/views/AutomaticTasks.vue')
  assert.match(dashboard, /\.device-overview-toolbar h2 \{[^}]*color: var\(--ui-text\)/)
  assert.match(phoneCss, /\.console-header h2 \{[^}]*color: var\(--ui-text\)/)
  assert.match(history, /\.history-panel h2 \{[^}]*color: var\(--ui-text\)/)
  assert.match(tasks, /\.page-heading h1 \{[^}]*color: var\(--ui-text\)/)
  assert.match(source('../src/components/commands/CommandTimeline.vue'), /color: var\(--ui-muted\)/)
  assert.match(source('../src/components/automation/AutomaticTaskList.vue'), /color: var\(--ui-muted\)/)
})

test('secondary copy and timestamps use --ui-muted instead of navy --ui-text', () => {
  const settings = source('../src/views/Settings.vue')
  const empty = source('../src/components/EmptyState.vue')
  const fieldRow = source('../src/components/FieldRow.vue')
  const debug = source('../src/components/DebugPanel.vue')
  const app = source('../src/App.vue')
  assert.match(settings, /<h3 class="text-lg font-bold text-\[var\(--ui-text\)\]">\{\{ t\('settingsMain\.security\.title'\) \}\}<\/h3>/)
  assert.match(settings, /t\('settingsMain\.security\.subtitle'\) \}\}<\/p>/)
  assert.match(settings, /text-\[var\(--ui-muted\)\]">\{\{ t\('settingsMain\.security\.subtitle'\)/)
  assert.match(empty, /text-\[var\(--ui-text\)\]">\{\{ title \}\}<\/div>/)
  assert.match(empty, /text-\[var\(--ui-muted\)\]">\{\{ subtitle \}\}<\/div>/)
  assert.match(fieldRow, /text-\[var\(--ui-muted\)\] shrink-0/)
  assert.match(debug, /text-\[var\(--ui-muted\)\]">\{\{ fmtTs/)
  assert.match(app, /text-\[var\(--ui-text\)\] tracking-tight/)
  assert.match(app, /text-\[14px\] text-\[var\(--ui-muted\)\]/)
})

test('login, logs, and AT terminal no longer leak the old teal palette', () => {
  const login = source('../src/views/Login.vue')
  const logs = source('../src/views/Logs.vue')
  const atTerminal = source('../src/components/DeviceAtTab.vue')
  const leftover = /#071014|#67d2ca|#8ff7cb|#263a40|#081014|#050706|#c8d5ce|#66e9ad|#38bdb4|#102a2e|#06120e|rgba\(\s*92,\s*234,\s*177/
  assert.doesNotMatch(login, leftover)
  assert.doesNotMatch(logs, leftover)
  assert.doesNotMatch(atTerminal, leftover)
  assert.match(login, /background:[\s\S]*var\(--ui-bg\)/)
  assert.match(login, /class="login-page"/)
  assert.match(login, /class="login-identity"/)
  assert.doesNotMatch(login, /login-landing|WorkspacePreviewCard|信号日历|选择模组/)
  assert.doesNotMatch(login, /linear-gradient\(145deg, var\(--ui-nav\)/)
  assert.match(logs, /background: var\(--ui-console\);/)
  assert.match(logs, /\.log-console-header strong \{\s*color: var\(--ui-console-text\);/)
  assert.match(logs, /\.log-console-header span \{\s*color: var\(--ui-console-muted\);/)
  assert.match(atTerminal, /background: var\(--ui-console\);/)
  assert.match(shell, /background: var\(--ui-nav-surface\);/)
  assert.doesNotMatch(shell, /text-white/)
})
