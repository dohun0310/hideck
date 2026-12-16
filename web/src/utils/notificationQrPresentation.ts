import { t } from '../i18n'
import type { NotificationQRSession } from '../services/notification-onboarding'

export type NotificationQRTone = 'neutral' | 'active' | 'success' | 'warning' | 'danger'

export type NotificationQRPresentation = {
  label: string
  tone: NotificationQRTone
}

export function notificationQRPresentation(
  session: NotificationQRSession | null,
  connected: boolean
): NotificationQRPresentation {
  if (!session) {
    return connected ? { label: t('notificationUi.qrStates.configured'), tone: 'success' } : { label: t('notificationUi.qrStates.notConnected'), tone: 'neutral' }
  }
  if (session.status === 'wait') return { label: t('notificationUi.qrStates.waitingScan'), tone: 'active' }
  if (session.status === 'scaned') return { label: t('notificationUi.qrStates.scanned'), tone: 'active' }
  if (session.status === 'expired') return { label: t('notificationUi.qrStates.expired'), tone: 'warning' }
  if (session.status === 'error') return { label: t('notificationUi.qrStates.failed'), tone: 'danger' }
  if (session.applied) return { label: t('notificationUi.qrStates.connected'), tone: 'success' }
  return { label: t('notificationUi.qrStates.pendingApply'), tone: 'warning' }
}

export function shouldShowQRActivateHint(
  session: NotificationQRSession | null,
  connected = false
): boolean {
  if (session?.status === 'scaned' || session?.status === 'confirmed' || session?.applied === true) {
    return true
  }
  return connected
}
