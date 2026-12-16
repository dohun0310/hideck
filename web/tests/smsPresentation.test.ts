import assert from 'node:assert/strict'
import test from 'node:test'
import { computed } from 'vue'
import { locale, setLocale } from '../src/i18n/index.ts'

import type { DeviceMgmtListItem } from '../src/types/api'
import {
  createSmsConversationContext,
  createSmsDeviceChannels,
  normalizeSmsUnreadCount,
  smsPeerInitial,
  smsUnreadBadge
} from '../src/utils/smsPresentation'

setLocale('en')

function device(overrides: Partial<DeviceMgmtListItem> = {}): DeviceMgmtListItem {
  return {
    id: 'wwan0',
    name: 'EC25-01',
    running: true,
    healthy: true,
    control_online: true,
    network_connected: true,
    public_ip: '',
    sms_enabled: true,
    network_enabled: true,
    ...overrides
  }
}

test('presents device channels with explicit online text and real operator', () => {
  const rows = createSmsDeviceChannels([
    device({ modem: { operator: 'giffgaff' } }),
    device({ id: 'wwan1', name: 'EC25-02', control_online: false })
  ])

  assert.equal(rows[0].statusLabel, '1/2 online')
  assert.equal(rows[1].detail, 'Online · giffgaff')
  assert.equal(rows[1].accessibilityLabel, 'EC25-01, Online, giffgaff')
  assert.equal(rows[2].statusLabel, 'Offline')
})

test('conversation context exposes only backend readiness facts', () => {
  const readyDevice = device({
    modem: { operator: 'giffgaff' },
    vowifi_runtime: { sms_ready: true, ims_ready: true }
  })
  const ready = createSmsConversationContext({
    selectedDeviceId: 'all',
    thread: { deviceId: 'wwan0', lastDeviceName: 'fallback' },
    devices: [readyDevice]
  })
  const unknown = createSmsConversationContext({ selectedDeviceId: 'all', thread: null, devices: [] })

  assert.deepEqual(ready, {
    deviceLabel: 'EC25-01',
    operatorLabel: 'giffgaff',
    smsLabel: 'VoWiFi · SMS ready',
    smsTone: 'success',
    imsLabel: 'IMS registered',
    imsTone: 'success'
  })
  assert.equal(unknown.operatorLabel, 'Carrier not reported')
  assert.equal(unknown.smsLabel, 'SMS status not reported')
  assert.equal(unknown.imsLabel, 'IMS status not reported')
})

test('conversation context reports outbound SMS ready when only the IMS receiver is unavailable', () => {
  const runtime = {
    ims_ready: true,
    sms_ready: false,
    sms_mo_ready: true,
    sms_ready_reason: 'IMS SMS receiver is not ready'
  }
  const context = createSmsConversationContext({
    selectedDeviceId: 'wwan0',
    thread: null,
    devices: [device({ vowifi_runtime: runtime })]
  })

  assert.equal(context.smsLabel, 'VoWiFi · SMS can send')
  assert.equal(context.smsTone, 'success')
})

test('unread badges and initials are explicit and bounded', () => {
  assert.equal(smsUnreadBadge(3), 3)
  assert.equal(smsUnreadBadge(-2), 0)
  assert.equal(smsUnreadBadge(3, true), 0)
  assert.equal(smsPeerInitial(' giffgaff '), 'G')
  assert.equal(smsPeerInitial(''), '—')
})

test('normalizes backend unread counts without inventing negative values', () => {
  assert.equal(normalizeSmsUnreadCount(7), 7)
  assert.equal(normalizeSmsUnreadCount(-3), 0)
  assert.equal(normalizeSmsUnreadCount(undefined), 0)
})

test('device labels react to the active locale', () => {
  const original = locale.value
  try {
    const rows = computed(() => createSmsDeviceChannels([device()]))
    assert.equal(rows.value[0].label, 'All devices')
    setLocale('ko')
    assert.equal(rows.value[0].label, '전체 장치')
    assert.equal(rows.value[0].statusLabel, '1/1 온라인')
    assert.equal(rows.value[1].detail, '온라인')
  } finally {
    setLocale(original)
  }
})
