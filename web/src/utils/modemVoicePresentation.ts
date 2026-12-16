import { t } from '../i18n'
import type { ModemVoiceStatus } from '../types/api'

export function modemVoicePresentation(status?: ModemVoiceStatus) {
  if (status?.phase === 'restarting') return { title: t('calls.modemVoice.restartingTitle'), detail: t('calls.modemVoice.restartingDetail'), tone: 'is-pending' as const }
  if (status?.last_error) return { title: t('calls.modemVoice.failedTitle'), detail: status.last_error, tone: 'is-failed' as const }
  if (status?.ready) return { title: t('calls.modemVoice.readyTitle'), detail: t('calls.modemVoice.readyDetail'), tone: 'is-ready' as const }
  if (status?.phase === 'preparing') return { title: t('calls.modemVoice.preparingTitle'), detail: t('calls.modemVoice.preparingDetail'), tone: 'is-pending' as const }
  return { title: t('calls.modemVoice.idleTitle'), detail: t('calls.modemVoice.idleDetail'), tone: 'is-idle' as const }
}

export function modemVoiceStages(status?: ModemVoiceStatus) {
  if (status?.phase === 'restarting') return [{ key: t('calls.modemVoice.audioStage'), ready: undefined }]
  return [{ key: t('calls.modemVoice.audioStage'), ready: status?.last_error ? false : status?.ready ? true : undefined }]
}
