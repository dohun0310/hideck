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

test('hides the content location line in the bubble text', () => {
  assert.equal(mmsNotificationText(summary), '[MMS 알림] 114 — [안내] 명의도용방지')
  assert.equal(mmsNotificationText('plain'), 'plain')
})

test('timeline renders MMS notifications as a bubble that holds the MMS content', () => {
  const source = readFileSync(new URL('../src/components/sms/SmsMessageTimeline.vue', import.meta.url), 'utf8')
  assert.match(source, /<SmsMmsContent v-if="isMmsNotification\(message\)" :message-id="message.id" :summary="mmsNotificationText\(message.content\)" \/>/)
  assert.match(source, /\.sms-message \.sms-mms-bubble \{/)
})
