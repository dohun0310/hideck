import assert from 'node:assert/strict'
import test from 'node:test'
import {
  buildWeComBotSettings,
  buildWeixinSettings,
  mergeIDs,
  splitIDs,
  weComBotFormFromSettings,
  weixinFormFromSettings
} from '../src/stores/notificationChannelForms'
import { notificationQRPresentation, shouldShowQRActivateHint } from '../src/utils/notificationQrPresentation'
import { setLocale } from '../src/i18n/index.ts'

setLocale('ko')

test('presents every QR state with explicit text and tone', () => {
  assert.deepEqual(notificationQRPresentation(null, false), { label: '연결되지 않음', tone: 'neutral' })
  assert.deepEqual(notificationQRPresentation(null, true), { label: '설정됨', tone: 'success' })
  assert.deepEqual(notificationQRPresentation({ session_id: '1', status: 'wait' }, false), { label: 'QR 스캔 대기', tone: 'active' })
  assert.deepEqual(notificationQRPresentation({ session_id: '1', status: 'scaned' }, false), { label: 'QR 스캔 완료, 확인 대기', tone: 'active' })
  assert.deepEqual(notificationQRPresentation({ session_id: '1', status: 'expired' }, false), { label: 'QR 코드 만료', tone: 'warning' })
  assert.deepEqual(notificationQRPresentation({ session_id: '1', status: 'error' }, false), { label: '연결 실패', tone: 'danger' })
  assert.deepEqual(notificationQRPresentation({ session_id: '1', status: 'confirmed', applied: true }, false), { label: '연결됨', tone: 'success' })
})

test('shows the first-chat activation hint after scan, after apply, and when already configured', () => {
  assert.equal(shouldShowQRActivateHint(null), false)
  assert.equal(shouldShowQRActivateHint({ session_id: '1', status: 'wait' }), false)
  assert.equal(shouldShowQRActivateHint({ session_id: '1', status: 'scaned' }), true)
  assert.equal(shouldShowQRActivateHint({ session_id: '1', status: 'confirmed' }), true)
  assert.equal(shouldShowQRActivateHint({ session_id: '1', status: 'confirmed', applied: true }), true)
  assert.equal(shouldShowQRActivateHint(null, true), true)
  assert.equal(shouldShowQRActivateHint({ session_id: '1', status: 'wait' }, true), true)
})

test('normalizes notification binding IDs without duplicates', () => {
  assert.deepEqual(splitIDs(' user-1, user-1, group-2, '), ['user-1', 'group-2'])
  assert.equal(mergeIDs('local-user', ['server-user', 'local-user']), 'local-user,server-user')
})

test('maps personal Weixin settings between API arrays and editable fields', () => {
  const form = weixinFormFromSettings({
    enabled: true,
    base_url: 'https://ilink.example.com',
    allowed_user_ids: ['user-1'],
    allowed_group_ids: ['group-1']
  })
  assert.equal(form.allowed_user_ids, 'user-1')
  assert.deepEqual(buildWeixinSettings(form), {
    enabled: true,
    base_url: 'https://ilink.example.com',
    allowed_user_ids: ['user-1'],
    allowed_group_ids: ['group-1']
  })
})

test('preserves masked WeCom Bot secrets while mapping manual settings', () => {
  const form = weComBotFormFromSettings({
    enabled: true,
    bot_id: 'bot-1',
    secret: '********',
    websocket_url: 'wss://openws.work.weixin.qq.com',
    allowed_user_ids: ['user-1'],
    allowed_group_ids: []
  })
  assert.equal(form.secret, '********')
  assert.equal(buildWeComBotSettings(form).secret, '********')
})
