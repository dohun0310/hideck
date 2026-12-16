import type {
  WiFiCallingHealthEvent,
  WiFiCallingHealthSnapshot,
  WiFiCallingHealthState
} from '../types/api'
import { formatDeviceDateTime } from './deviceTime'
import { t } from '../i18n'

export type WiFiCallingHealthTone = 'neutral' | 'success' | 'warning' | 'danger' | 'stopped'

const stateLabelKeys: Readonly<Record<WiFiCallingHealthState, string>> = Object.freeze({
  checking: 'deviceOps.health.state.checking',
  pending: 'deviceOps.health.state.pending',
  healthy: 'deviceOps.health.state.healthy',
  recovering: 'deviceOps.health.state.recovering',
  unavailable: 'deviceOps.health.state.unavailable',
  stopped: 'deviceOps.health.state.stopped'
})

const eventLabelKeys: Readonly<Record<WiFiCallingHealthEvent['kind'], string>> = Object.freeze({
  started: 'deviceOps.health.event.started',
  interrupted: 'deviceOps.health.event.interrupted',
  recovered: 'deviceOps.health.event.recovered',
  failed: 'deviceOps.health.event.failed',
  stopped: 'deviceOps.health.event.stopped'
})

export function wifiCallingHealthTone(state?: WiFiCallingHealthState): WiFiCallingHealthTone {
  switch (state) {
    case 'healthy': return 'success'
    case 'recovering': return 'warning'
    case 'unavailable': return 'danger'
    case 'stopped': return 'stopped'
    default: return 'neutral'
  }
}

export function wifiCallingHealthLabel(health?: WiFiCallingHealthSnapshot): string {
  if (!health) return t('deviceOps.health.noData')
  return wifiCallingHealthStateLabel(health.state)
}

export function wifiCallingHealthStateLabel(state?: WiFiCallingHealthState): string {
  if (!state) return t('deviceOps.health.unknown')
  const key = stateLabelKeys[state]
  return key ? t(key) : t('deviceOps.health.unknown')
}

export function wifiCallingHealthDetail(health?: WiFiCallingHealthSnapshot): string {
  if (!health) return t('deviceOps.health.noRecord')
  if (!health.measured && health.state === 'unavailable') return health.last_reason || t('deviceOps.health.startFailed')
  if (!health.active) return health.last_reason ? t('deviceOps.health.stopReason', { reason: health.last_reason }) : t('deviceOps.health.sessionEnded')
  if (health.state === 'pending') return t('deviceOps.health.pendingDetail')
  if (!health.measured) return t('deviceOps.health.notMeasured')
  if (health.state === 'healthy') return t('deviceOps.health.stableDetail', { duration: formatHealthDuration(health.stable_seconds) })
  return health.last_reason || t('deviceOps.health.waitRecover')
}

export function formatHealthDuration(value: number | undefined): string {
  const seconds = Math.max(0, Math.floor(Number(value) || 0))
  if (seconds < 60) return t('deviceOps.health.dur.seconds', { n: seconds })
  const minutes = Math.floor(seconds / 60)
  if (minutes < 60) return t('deviceOps.health.dur.minutes', { n: minutes })
  const hours = Math.floor(minutes / 60)
  const remainderMinutes = minutes % 60
  if (hours < 24) return remainderMinutes
    ? t('deviceOps.health.dur.hoursMinutes', { h: hours, m: remainderMinutes })
    : t('deviceOps.health.dur.hours', { h: hours })
  const days = Math.floor(hours / 24)
  const remainderHours = hours % 24
  return remainderHours
    ? t('deviceOps.health.dur.daysHours', { d: days, h: remainderHours })
    : t('deviceOps.health.dur.days', { d: days })
}

export function formatHealthAvailability(health?: WiFiCallingHealthSnapshot): string {
  if (!health?.measured) return '--'
  const availability = Math.max(0, Math.min(100, Number(health.availability) || 0))
  return `${availability.toFixed(availability === 100 ? 0 : 1)}%`
}

export function wifiCallingHealthEventLabel(event: WiFiCallingHealthEvent): string {
  const key = eventLabelKeys[event.kind]
  return key ? t(key) : t('deviceOps.health.event.changed')
}

export function formatHealthEventTime(value?: string): string {
  if (!value) return '--'
  return formatDeviceDateTime(value, { fallback: value })
}

export function healthSegmentDuration(startedAt: string, endedAt: string): number {
  const start = Date.parse(startedAt)
  const end = Date.parse(endedAt)
  if (!Number.isFinite(start) || !Number.isFinite(end) || end <= start) return 1
  return Math.max(1, Math.round((end - start) / 1000))
}
