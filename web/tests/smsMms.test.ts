import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import test from 'node:test'
import { isMmsNotification, mmsNotificationText } from '../src/utils/smsMms'

const summary = '[MMS 알림] 114 — [안내] 명의도용방지\nhttp://s-mmsc.ktfwing.com:9083/63vQCFH000DGV00'

test('detects received MMS notification summaries only', () => {
  assert.equal(isMmsNotification({ type: 1, content: summary }), true)
  assert.equal(isMmsNotification({ type: 2, content: summary }), false)
  assert.equal(isMmsNotification({ type: 1, content: '일반 문자 [MMS 알림]' }), false)
})

test('shows only the MMS preview and hides notification metadata', () => {
  assert.equal(mmsNotificationText(summary), '[안내] 명의도용방지')
  assert.equal(mmsNotificationText('[MMS 알림] 114 — https://mmsc.example.test/id'), '')
  assert.equal(mmsNotificationText('[MMS 알림] 114\r\nhttps://mmsc.example.test/id'), '')
  assert.equal(mmsNotificationText('[MMS 알림] — 미리보기 — 본문'), '미리보기 — 본문')
  assert.equal(mmsNotificationText('plain\nhttps://example.test'), 'plain\nhttps://example.test')
})

test('timeline renders MMS notifications as a bubble that holds the MMS content', () => {
  const source = readFileSync(new URL('../src/components/sms/SmsMessageTimeline.vue', import.meta.url), 'utf8')
  assert.match(source, /<SmsMmsContent v-if="isMmsNotification\(message\)" :message-id="message.id" :summary="mmsNotificationText\(message.content\)" \/>/)
  assert.match(source, /\.sms-message \.sms-mms-bubble \{/)
})

test('thread previews strip MMS metadata before truncation and search indexing', () => {
  const source = readFileSync(new URL('../src/services/sms.ts', import.meta.url), 'utf8')
  assert.match(source, /isMmsNotification\(\{ type: contact.last_type, content \}\) \? mmsNotificationText\(content\) : content/)
  assert.match(source, /lastMessage: preview.slice\(0, 80\)/)
  assert.match(source, /lastMessageLower: preview.toLowerCase\(\)/)
})

test('the MMS bubble only renders a nonempty fallback without raw fetch errors', () => {
  const source = readFileSync(new URL('../src/components/sms/SmsMmsContent.vue', import.meta.url), 'utf8')
  assert.match(source, /<span v-if="summary" class="sms-mms-text">/)
  assert.doesNotMatch(source, /result\.error\.message/)
})
