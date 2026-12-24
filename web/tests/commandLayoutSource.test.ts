import assert from 'node:assert/strict'
import { readFile } from 'node:fs/promises'
import test from 'node:test'

const commandsView = await readFile(new URL('../src/views/Commands.vue', import.meta.url), 'utf8')
const balanceDrawer = await readFile(new URL('../src/components/commands/BalanceDrawer.vue', import.meta.url), 'utf8')
const commandChat = await readFile(new URL('../src/components/commands/CommandChat.vue', import.meta.url), 'utf8')
const commandTimeline = await readFile(new URL('../src/components/commands/CommandTimeline.vue', import.meta.url), 'utf8')
const commandAudioPlayer = await readFile(new URL('../src/components/commands/CommandAudioPlayer.vue', import.meta.url), 'utf8')
const commandComposer = await readFile(new URL('../src/components/commands/CommandComposer.vue', import.meta.url), 'utf8')
const balancePanel = await readFile(new URL('../src/components/commands/BalancePanel.vue', import.meta.url), 'utf8')
const ruleEditor = await readFile(new URL('../src/components/commands/RuleEditorDrawer.vue', import.meta.url), 'utf8')
const commandService = await readFile(new URL('../src/services/commands.ts', import.meta.url), 'utf8')
const globalStyles = await readFile(new URL('../src/style.css', import.meta.url), 'utf8')

test('command surfaces no longer embed Chinese UI copy', async () => {
  const paths = [
    'components/commands/BalancePanel.vue',
    'components/commands/CommandAudioPlayer.vue',
    'components/commands/CommandChat.vue',
    'components/commands/CommandComposer.vue',
    'components/commands/CommandTimeline.vue',
    'components/commands/ManualBalanceDialog.vue',
    'utils/commandInput.ts',
    'utils/commandPresentation.ts',
    'utils/manualBalance.ts',
    'composables/useCommandRuntimeStatus.ts',
    'constants/atTemplates.ts'
  ]
  for (const path of paths) {
    const content = await readFile(new URL(`../src/${path}`, import.meta.url), 'utf8')
    assert.ok(!/\p{Script=Han}/u.test(content), `${path} still contains Chinese UI copy`)
  }
})

test('command workspace keeps an inline responsive balance rail beside the conversation', () => {
  const chatIndex = commandsView.indexOf('<CommandChat')
  const balanceIndex = commandsView.indexOf('<BalanceDrawer')

  assert.ok(chatIndex >= 0, 'independent chat is present')
  assert.ok(balanceIndex > chatIndex, 'balance rail follows chat inside the workspace')
  assert.match(balanceDrawer, /class="balance-rail"/)
  assert.match(balanceDrawer, /<BalancePanel/)
  assert.doesNotMatch(balanceDrawer, /<el-drawer/)
  assert.match(commandsView, /grid-template-columns:\s*minmax\(0, 1fr\) clamp\(300px, 25vw, 360px\)/)
  assert.match(commandChat, /WalletIcon/)
  assert.match(commandChat, /:events="visibleEvents"/)
  assert.match(commandChat, /:balance-queries="visibleBalanceQueries"/)
  assert.match(commandTimeline, /<BalanceMessage v-else/)
})

test('VoWiFi command results render authenticated MP3 playback', () => {
  assert.match(commandTimeline, /<CommandAudioPlayer/)
  assert.match(commandAudioPlayer, /commandService\.recording/)
  assert.match(commandAudioPlayer, /URL\.createObjectURL/)
  assert.match(commandAudioPlayer, /URL\.revokeObjectURL/)
  assert.match(commandAudioPlayer, /<audio[\s\S]*preload="metadata"/)
  assert.doesNotMatch(commandAudioPlayer, /<audio[^>]*controls/)
  assert.match(commandAudioPlayer, /:aria-label="t\('commandCenter\.audio\.progress'\)"/)
  assert.match(commandAudioPlayer, /:aria-label="t\('commandCenter\.audio\.volume'\)"/)
  assert.equal((commandAudioPlayer.match(/<Slider\b/g) || []).length, 2)
  assert.doesNotMatch(commandAudioPlayer, /type="range"/)
  assert.match(commandAudioPlayer, /\.playback-range, \.volume-range \{ height: 44px; \}/)
  assert.match(commandAudioPlayer, /\.volume-controls \{ grid-column: 1 \/ -1;/)
  assert.match(commandAudioPlayer, /togglePlayback/)
  assert.match(commandAudioPlayer, /toggleMuted/)
  assert.match(commandAudioPlayer, /handleMediaError/)
  assert.match(commandAudioPlayer, /loadRecording\(attachment\.recording\)/)
})

test('command history uses separated rows with visible event status', () => {
  assert.match(commandChat, /aria-labelledby="command-history-title"/)
  assert.match(commandChat, /t\('commandCenter\.chat\.streamLive'\)/)
  assert.match(commandChat, /class="device-target"/)
  assert.match(commandTimeline, /class="timeline-track"/)
  assert.match(commandTimeline, /class="event-marker"/)
  assert.match(commandTimeline, /`tone-\$\{item\.presentation\.tone\}`/)
  assert.match(commandTimeline, /\.tone-sent \{ color: var\(--ui-communication\); \}/)
  assert.match(commandTimeline, /\.tone-running, \.tone-waiting \{ color: var\(--ui-warning\); \}/)
  assert.match(commandTimeline, /\.tone-parsed \{ color: var\(--ui-info\); \}/)
  assert.match(commandTimeline, /\.tone-success \{ color: var\(--ui-success\); \}/)
  assert.match(commandTimeline, /\.tone-danger \{ color: var\(--ui-danger\); \}/)
  assert.equal((globalStyles.match(/--ui-info:/g) || []).length, 2)
  assert.doesNotMatch(commandTimeline, /class="message"/)
})

test('command composer source stays visible above the mobile safe area', () => {
  assert.match(commandComposer, /env\(safe-area-inset-bottom\)/)
  assert.match(commandComposer, /@media \(max-width: 1023px\).*position:\s*sticky;\s*bottom:\s*0;/s)
  assert.match(commandComposer, /@media \(max-width: 820px\).*bottom:\s*calc\(72px \+ env\(safe-area-inset-bottom\)\)/s)
  assert.match(commandComposer, /v-for="definition in definitions"/)
  assert.match(commandComposer, /definition\.dangerous/)
  assert.match(commandComposer, /retargetDeviceCommand/)
  assert.match(commandComposer, /prefers-reduced-motion: reduce/)
})

test('command workspace stacks cleanly at the application mobile boundary', () => {
  assert.match(commandsView, /@media \(max-width: 1023px\)[\s\S]*grid-template-columns:\s*minmax\(0, 1fr\)/)
  assert.match(commandsView, /height:\s*max\(34rem, 76dvh\)/)
  assert.match(balanceDrawer, /@media \(max-width: 1023px\)[\s\S]*border-top:[^;]+;\s*border-left:\s*0;/)
  assert.match(commandChat, /@media \(max-width: 680px\)[\s\S]*\.chat-actions > button \{ min-height: 44px/)
  assert.match(commandTimeline, /@media \(prefers-reduced-motion: reduce\)/)
})

test('command realtime stream starts before secondary page data finishes', () => {
  const pageDataIndex = commandsView.indexOf('const pageData = Promise.all')
  const historyIndex = commandsView.indexOf('const eventsLoaded = await loadEvents()')
  const connectIndex = commandsView.indexOf('if (eventsLoaded) startEventStream()')
  const pageDataAwaitIndex = commandsView.indexOf('await pageData')

  assert.ok(pageDataIndex >= 0)
  assert.ok(historyIndex > pageDataIndex)
  assert.ok(connectIndex > historyIndex)
  assert.ok(pageDataAwaitIndex > connectIndex)
  assert.match(commandsView, /const eventsLoaded = await loadEvents\(\)\s+if \(disposed\) return\s+if \(eventsLoaded\) startEventStream\(\)/)
  assert.match(commandsView, /stream\.setLastEventId\(events\.value\.at\(-1\)\?\.id \?\? 0\)/)
  assert.match(commandChat, /streamStarted \? t\('commandCenter\.chat\.streamReconnecting'\) : t\('commandCenter\.chat\.streamPaused'\)/)
  assert.match(commandsView, /await pageData\s+if \(disposed\) return/)
  assert.match(commandsView, /onUnmounted\(\(\) => \{\s+disposed = true/)
})

test('command timeline opens at the latest record without stealing historical reading position', () => {
  assert.match(commandTimeline, /ref="timelineScroll"/)
  assert.match(commandTimeline, /captureVisibleAnchor/)
  assert.match(commandTimeline, /restoreVisibleAnchor/)
  assert.match(commandTimeline, /followingLatest\.value/)
  assert.match(commandTimeline, /t\('commandCenter\.timeline\.newRecords', \{ count: pendingRecordCount \}\)/)
  assert.match(commandTimeline, /prefers-reduced-motion: reduce/)
  assert.match(commandChat, /:history-version="historyVersion"/)
  assert.match(commandsView, /historyVersion\.value \+= 1/)
})

test('command runtime state refreshes periodically and exposes a unified manual refresh', () => {
  assert.match(commandsView, /runtimeStatus\.startPolling\(\)/)
  assert.match(commandsView, /runtimeStatus\.refresh\(\{ background: true \}\)/)
  assert.match(commandsView, /@refresh="refreshAll"/)
  assert.match(commandsView, /stream\.lastError\.value/)
  assert.match(commandChat, /:aria-label="t\('commandCenter\.chat\.refreshTooltip'\)"/)
  assert.match(commandChat, /:loading="refreshing"/)
  assert.match(commandChat, /class="sync-warning" role="status"/)
  assert.match(commandChat, /:context-key="`\$\{selectedDevice\}:\$\{refreshVersion\}`"/)
})

test('carrier rule manager uses the real backend CRUD contract', () => {
  assert.match(commandService, /api\.get\('\/carrier-query-rules'\)/)
  assert.match(commandService, /createRule[\s\S]*api\.post\('\/carrier-query-rules', rule\)/)
  assert.match(commandService, /updateRule[\s\S]*api\.put\(`\/carrier-query-rules\/\$\{encodeURIComponent\(id\)\}`, rule\)/)
  assert.match(commandService, /deleteRule[\s\S]*api\.delete\(`\/carrier-query-rules\/\$\{encodeURIComponent\(id\)\}`\)/)
  assert.match(commandsView, /updating\s*\? await commandService\.updateRule\(rule\.id, rule\)/)
  assert.match(commandsView, /: await commandService\.createRule\(rule\)/)
  assert.match(commandsView, /const refreshed = await loadRules\(\)/)
})

test('carrier rule source and mutation states are explicit without demo data', () => {
  assert.match(balancePanel, /t\('commandCenter\.balancePanel\.ruleLibrary'\)/)
  assert.match(balancePanel, /t\('commandCenter\.balancePanel\.ruleLibraryHint'\)/)
  assert.match(balancePanel, /v-else-if="rulesError"[\s\S]*role="alert"/)
  assert.match(ruleEditor, /t\('commandCenter\.ruleEditor\.liveLibrary'\)/)
  assert.match(ruleEditor, /t\('commandCenter\.ruleEditor\.liveLibraryHint'\)/)
  assert.match(ruleEditor, /t\('commandCenter\.ruleEditor\.noCustom'\)/)
  assert.match(ruleEditor, /t\('commandCenter\.ruleEditor\.customNotLoaded'\)/)
  assert.match(ruleEditor, /t\('commandCenter\.ruleEditor\.customTab', \{ count: loaded \? custom\.length : '—' \}\)/)
  assert.match(ruleEditor, /t\('commandCenter\.ruleEditor\.builtInTab', \{ count: loaded \? builtIn\.length : '—' \}\)/)
  assert.match(ruleEditor, /t\('commandCenter\.ruleEditor\.readonlyHint'\)/)
  assert.match(ruleEditor, /@click="startEditing\(rule\)"/)
  assert.match(ruleEditor, /commandCenter\.ruleEditor\.saveOverride/)
  assert.match(balancePanel, /emit\('editRule', rule\)/)
  assert.match(ruleEditor, /@click="emit\('delete', rule\.id\)"/)
  assert.match(ruleEditor, /t\('commandCenter\.ruleEditor\.restoreAria', \{ id: rule\.id \}\)/)
  assert.match(ruleEditor, /RotateCcwIcon/)
  assert.match(ruleEditor, /t\('commandCenter\.ruleEditor\.restoreBuiltIn'\)/)
  assert.match(ruleEditor, /@click="requestRestore\(rule\.id, \$event\)"/)
  assert.match(ruleEditor, /t\('commandCenter\.ruleEditor\.restoreDescription'\)/)
  assert.match(ruleEditor, /@click="confirmRestore"/)
  assert.match(ruleEditor, /aria-labelledby="restore-built-in-title"/)
  assert.match(ruleEditor, /aria-describedby="restore-built-in-description"/)
  assert.match(ruleEditor, /restoreCancelButton\.value\?\.\$el\?\.focus\(\)/)
  assert.match(ruleEditor, /trigger\?\.focus\(\)/)
  assert.match(ruleEditor, /if \(!isOverride\(restorePendingID\.value\)\)/)
  assert.match(ruleEditor, /props\.builtIn\.map\(\(rule\) => rule\.id\)/)
  assert.match(ruleEditor, /data-builtin-rule-id/)
  assert.match(ruleEditor, /:close-on-escape="!mutationBusy"/)
  assert.match(ruleEditor, /:close-on-click-outside="!mutationBusy"/)
  assert.match(ruleEditor, /:show-close-button="!mutationBusy"/)
  assert.match(ruleEditor, /if \(!open && mutationBusy\.value\) return/)
  assert.match(commandsView, /@restore="restoreBuiltInRule"/)
  assert.match(commandsView, /removeRule\(id, 'commandCenter\.view\.builtInRestored'\)/)
  assert.match(ruleEditor, /emit\('save',[\s\S]*isExisting\.value\)/)
  assert.match(ruleEditor, /loading: props\.loading,[\s\S]*saving: props\.saving/)
  assert.match(ruleEditor, /class="rule-select" :disabled="mutationBusy"/)
  assert.match(commandsView, /async function loadRules\(\) \{\s+if \(ruleOperationBlocked\.value\) return false/)
  assert.ok((commandsView.match(/if \(ruleOperationBlocked\.value\) return/g) || []).length >= 4)
  assert.match(commandsView, /savingRule\.value = false\s+const refreshed = await loadRules\(\)/)
  assert.match(commandsView, /deletingRuleID\.value = ''\s+const refreshed = await loadRules\(\)/)
  assert.match(ruleEditor, /min-height: 44px/)
  assert.doesNotMatch(ruleEditor, /\b(?:mock|fixture|demo)\b/i)
})

test('carrier rules remain fully reachable in a right-side management tray', () => {
  assert.match(balancePanel, /const effectiveRules = computed/)
  assert.doesNotMatch(balancePanel, /effectiveCarrierRules\([^\n]+\)\.slice\(0, 4\)/)
  assert.match(balancePanel, /v-for="rule in effectiveRules"/)
  assert.match(balancePanel, /t\('commandCenter\.balancePanel\.scrollHint', \{ count: effectiveRules\.length \}\)/)
  assert.match(balancePanel, /:aria-label="t\('commandCenter\.balancePanel\.editBuiltInAria'\)"[\s\S]*emit\('editBuiltInRules'\)/)
  assert.match(balancePanel, /rules-edit-button/)
  assert.match(balanceDrawer, /@edit-built-in-rules="emit\('editBuiltInRules'\)"/)
  assert.match(commandsView, /@edit-built-in-rules="openBuiltInRuleEditor"/)
  assert.match(commandsView, /openRuleEditor\(null, 'builtin'\)/)
  assert.match(commandsView, /:initial-tab="rulesInitialTab"/)
  assert.match(ruleEditor, /resetEditor\(props\.initialTab\)/)
  assert.match(balancePanel, /\.rule-list \{[^}]*overflow-y: auto;/)
  assert.match(ruleEditor, /<Sheet :open="modelValue"[\s\S]*<SheetContent[\s\S]*side="right"/)
  assert.match(ruleEditor, /class="command-rule-drawer\b/)
  assert.match(ruleEditor, /border-radius: var\(--ui-radius-lg\) 0 0 var\(--ui-radius-lg\)/)
  assert.match(ruleEditor, /t\('commandCenter\.ruleEditor\.overriddenTag'\)/)
})