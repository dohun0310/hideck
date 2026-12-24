import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import test from 'node:test'

const smsView = readFileSync(new URL('../src/views/Sms.vue', import.meta.url), 'utf8')
const deviceRail = readFileSync(new URL('../src/components/sms/SmsDeviceRail.vue', import.meta.url), 'utf8')
const threadList = readFileSync(new URL('../src/components/sms/SmsThreadListPane.vue', import.meta.url), 'utf8')
const conversationHeader = readFileSync(new URL('../src/components/sms/SmsConversationHeader.vue', import.meta.url), 'utf8')
const messageTimeline = readFileSync(new URL('../src/components/sms/SmsMessageTimeline.vue', import.meta.url), 'utf8')
const composer = readFileSync(new URL('../src/components/sms/SmsComposer.vue', import.meta.url), 'utf8')
const smsService = readFileSync(new URL('../src/services/sms.ts', import.meta.url), 'utf8')

test('on narrow screens opening a thread replaces the list and Back restores list navigation', () => {
  assert.match(smsView, /v-show="!isNarrowLayout \|\| !selectedThread"[\s\S]*?<SmsDeviceRail[\s\S]*?<SmsThreadListPane/)
  assert.match(smsView, /<section\s+v-show="!isNarrowLayout \|\| selectedThread"[\s\S]*?:show-back="isNarrowLayout"[\s\S]*?@back="returnToThreads"/)
  assert.match(smsView, /function returnToThreads\(\) \{[\s\S]*?clearSelectedThread\(true\)[\s\S]*?await nextTick\(\)[\s\S]*?\.focus\(/)
  assert.match(smsView, /async function openThread[\s\S]*?selectThread\(key\)[\s\S]*?await nextTick\(\)[\s\S]*?\.focus\(/)
})

test('SMS history scrolls independently of a persistent, solid composer', () => {
  assert.match(smsView, /class="sms-conversation-pane"[\s\S]*?ref="detailScrollbar"[\s\S]*?<SmsMessageTimeline[\s\S]*?<SmsComposer/)
  assert.match(smsView, /\.sms-detail-scroll\s*\{[^}]*overflow-y:\s*auto/)
  assert.match(composer, /\.sms-composer\s*\{[^}]*background:\s*var\(--ui-surface\)/)
  assert.doesNotMatch(smsView, /ui-workspace-glow|bg-white\/70/)
  assert.match(messageTimeline, /<SmsMmsContent v-if="isMmsNotification\(message\)"/)
})

test('IME confirmation never sends a draft while Enter remains a shortcut', () => {
  assert.match(composer, /@keydown\.enter\.exact="sendOnEnter"/)
  assert.match(composer, /function sendOnEnter\(event: Event\) \{\s*if \([^\n]*event\.isComposing[^\n]+\) return\s*event\.preventDefault\(\)\s*emit\('send'\)/)
})

test('SMS workspace gives conversation details more room than navigation on wide screens', () => {
  assert.match(smsView, /grid-template-columns:\s*clamp\(260px, 30%, 340px\) minmax\(0, 1fr\)/)
  assert.match(smsView, /\.sms-workspace\.is-narrow\s*\{\s*grid-template-columns:\s*minmax\(0, 1fr\)/)
})

test('device filter exposes textual status and accessible keyboard selection', () => {
  assert.match(deviceRail, /<label id="sms-device-label" for="sms-device"/)
  assert.match(deviceRail, /<Select\s+:model-value="selectedId"/)
  assert.match(deviceRail, /<SelectTrigger id="sms-device"[^>]*aria-labelledby="sms-device-label"/)
  assert.match(deviceRail, /@update:model-value="\(value\) => emit\('select', String\(value \?\? ''\)\)"/)
  assert.match(deviceRail, /<SelectItem[^>]*:value="item.id"[^>]*>\{\{ `\$\{item.label\} · \$\{item.detail\}` \}\}<\/SelectItem>/)
})

test('thread pane preserves virtual scrolling and all production entries', () => {
  assert.match(threadList, /<RecycleScroller/)
  assert.match(threadList, /emit\('newMessage'\)/)
  assert.match(threadList, /emit\('select', thread\.key\)/)
  assert.match(threadList, /emit\('delete', thread\)/)
  assert.match(threadList, /LONG_PRESS_MS = 450/)
})

test('conversation pane exposes real runtime context and explicit message status', () => {
  assert.match(smsView, /createSmsConversationContext/)
  assert.match(conversationHeader, /context\.operatorLabel/)
  assert.match(conversationHeader, /context\.smsLabel/)
  assert.match(conversationHeader, /context\.imsLabel/)
  assert.match(messageTimeline, /if \(message\.status === 2\) return t\('messaging\.sms\.timeline\.submitted'\)/)
  assert.match(messageTimeline, /if \(message\.status === 3\) return t\('messaging\.sms\.timeline\.sendFailed'\)/)
  assert.match(smsView, /t\('deviceSmsScreens\.sms\.recipientHint'\)/)
  assert.doesNotMatch(smsView, /短信已按本卡地区提交至/)
  assert.match(messageTimeline, /max-width: min\(86%, 65ch\)/)
})

test('conversation actions remain wired to production handlers', () => {
  assert.match(smsView, /@refresh="\(\) => void fetchMessagesAndThread\(false\)"/)
  assert.match(smsView, /@delete="selectedThread && void confirmDeleteThread\(selectedThread\)"/)
  assert.match(smsView, /@load-more="loadMoreHistory"/)
  assert.match(smsView, /@delete="\(message\) => void confirmDeleteMessage\(message\)"/)
  assert.match(smsView, /@send="sendToCurrentThread"/)
  assert.match(composer, /messaging\.sms\.composer\.shortcut/)
})

test('send dialog lays out the recipient input and contact picker without an appended control', () => {
  assert.match(smsView, /class="sms-recipient-field"/)
  assert.match(smsView, /class="sms-contact-picker-button"/)
  assert.match(smsView, /grid-template-columns: minmax\(0, 1fr\) auto/)
  assert.doesNotMatch(smsView, /template #append/)
})

test('narrow layout uses the same available-width signal for view selection and Back', () => {
  assert.match(smsView, /new ResizeObserver\(\(\) => \{\s*syncSmsPageWidth\(\)/)
  assert.match(smsView, /:class="\{ 'is-narrow': isNarrowLayout \}"/)
  assert.match(conversationHeader, /v-if="showBack"[^>]*@click="emit\('back'\)"/)
})

test('unread presentation and history failures stay explicit', () => {
  assert.match(smsService, /unreadCount: normalizeSmsUnreadCount\(contact\.unread_count\)/)
  assert.match(smsView, /:items="presentedThreads"/)
  assert.match(smsView, /const presentedThreads = computed\(\(\) => \{\s*return filteredThreads\.value\s*\}\)/)
  assert.doesNotMatch(smsView, /sms_thread_last_seen|localStorage/)
  assert.match(smsView, /messagesError\.value = result\.error/)
  assert.match(smsView, /messagesError\.value = toAppError\(error\)/)
  assert.doesNotMatch(smsView, /Ignore history load errors/)
  assert.match(messageTimeline, /messaging\.sms\.timeline\.emptySubtitle/)
})

test('conversation opens the latest page on demand and follows new messages', () => {
  assert.match(smsView, /SMS_THREAD_PAGE_SIZE/)
  assert.match(smsView, /scrollToBottom: !viewingTarget.value/)
  assert.match(smsView, /threadAlreadyHasLatest/)
  assert.match(smsView, /mergeSmsThreadPages/)
  assert.match(smsView, /followingLatest.value = isNearTimelineEnd/)
  assert.match(smsView, /@latest="\(\) => void showLatestMessages\(\)"/)
  assert.doesNotMatch(smsView, /limit: 80/)
})

test('switching conversations clears prior content before requesting the next thread', () => {
  const selectionStart = smsView.indexOf('async function selectThread')
  const selectionEnd = smsView.indexOf('async function applyThreadSeen', selectionStart)
  const selectionSource = smsView.slice(selectionStart, selectionEnd)
  const keyUpdate = selectionSource.indexOf('selectedThreadKey.value = key')
  const contentReset = selectionSource.indexOf('threadMessages.value = []')
  const nextRequest = selectionSource.indexOf('await fetchThreadLatest(silent)')

  assert.ok(keyUpdate >= 0)
  assert.ok(contentReset > keyUpdate)
  assert.ok(nextRequest > contentReset)
  assert.match(smsView, /const requestThreadKey = selectedThreadKey\.value/)
  assert.match(smsView, /if \(selectedThreadKey\.value !== requestThreadKey\) return/)
})

test('SMS components and their helpers contain no hardcoded Chinese text', () => {
  const sources = [deviceRail, threadList, conversationHeader, messageTimeline, composer, smsService,
    ...[
      '../src/components/sms/SmsNotificationCenter.vue',
      '../src/utils/smsPresentation.ts',
      '../src/utils/smsReceptionPresentation.ts',
      '../src/utils/smsMessageTarget.ts',
      '../src/utils/smsNotifications.ts'
    ].map(path => readFileSync(new URL(path, import.meta.url), 'utf8'))
  ]
  for (const source of sources) assert.doesNotMatch(source, /\p{Script=Han}/u)
})
