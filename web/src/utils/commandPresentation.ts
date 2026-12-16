import { t } from '../i18n'
import type { BalanceQuery, CommandEvent } from '../types/commands'

export type CommandEventTone = 'sent' | 'running' | 'success' | 'danger'
export type BalanceTone = 'running' | 'waiting' | 'parsed' | 'manual' | 'success' | 'danger'

export type CommandEventPresentation = Readonly<{
  title: string
  detail: string
  tone: CommandEventTone
}>

export type BalanceStatePresentation = Readonly<{
  label: string
  tone: BalanceTone
}>

export function commandSourceLabel(source?: string): string {
  const normalized = source?.trim().toLowerCase() || 'web'
  switch (normalized) {
    case 'web': return t('commandCenter.presentation.sources.web')
    case 'qq': return 'QQ Bot'
    case 'weixin': return t('commandCenter.presentation.sources.weixin')
    case 'wecom_bot': return t('commandCenter.presentation.sources.wecomBot')
    case 'telegram': return 'Telegram'
    case 'feishu': return t('commandCenter.presentation.sources.feishu')
    default: return normalized
  }
}

export function presentCommandEvent(event: CommandEvent): CommandEventPresentation {
  if (event.kind === 'accepted') {
    return {
      title: event.execution?.source && event.execution.source !== 'web' ? t('commandCenter.presentation.received') : t('commandCenter.presentation.sent'),
      detail: event.execution?.input || event.text || t('commandCenter.presentation.submitted'),
      tone: 'sent'
    }
  }
  if (event.kind === 'progress' || event.execution?.state === 'running') {
    return { title: t('commandCenter.presentation.running'), detail: event.text || t('commandCenter.presentation.runningDetail'), tone: 'running' }
  }
  if (event.kind === 'error' || event.execution?.state === 'failed') {
    return {
      title: t('commandCenter.presentation.failed'),
      detail: event.text || event.execution?.error || t('commandCenter.presentation.failedDetail'),
      tone: 'danger'
    }
  }
  return { title: t('commandCenter.presentation.succeeded'), detail: event.text || t('commandCenter.presentation.succeededDetail'), tone: 'success' }
}

export function presentBalanceState(query: BalanceQuery): BalanceStatePresentation {
  if (query.transport === 'manual') return { label: t('commandCenter.presentation.balanceManual'), tone: 'manual' }
  if (query.state === 'failed') return { label: t('commandCenter.presentation.balanceFailed'), tone: 'danger' }
  if (query.state === 'timed_out') return { label: t('commandCenter.presentation.balanceTimedOut'), tone: 'danger' }
  if (query.state === 'awaiting_reply') return { label: t('commandCenter.presentation.balanceAwaitingReply'), tone: 'waiting' }
  if (query.state === 'sending') return { label: t('commandCenter.presentation.balanceSending'), tone: 'running' }
  if (query.parse_state === 'parsed') return { label: t('commandCenter.presentation.balanceParsed'), tone: 'parsed' }
  return { label: t('commandCenter.presentation.balanceReceived'), tone: 'success' }
}

export function balanceResultText(query: BalanceQuery): string {
  if (query.amount) return [query.amount, query.currency].filter(Boolean).join(' ')
  if (query.summary) return query.summary
  if (query.state === 'completed') return t('commandCenter.presentation.carrierReplied')
  if (query.state === 'failed') return query.error || t('commandCenter.presentation.balanceQueryFailed')
  if (query.state === 'timed_out') return query.error || t('commandCenter.presentation.noReplyInTime')
  return t('commandCenter.presentation.awaitingCarrier')
}

export function balanceTransportLabel(query: BalanceQuery): string {
  if (query.transport === 'manual') return t('commandCenter.presentation.manualTransport')
  return query.transport === 'ussd' ? 'USSD' : 'SMS'
}