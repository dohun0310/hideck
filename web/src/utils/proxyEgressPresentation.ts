import { currentIntlLocale, t } from '../i18n'
import type { UpstreamProxyHealth } from './upstreamProxyHealth'
import type { ProxyPresentationTone } from './proxyPresentation'

export type ProxyEgressPresentation = Readonly<{
  label: string
  tone: ProxyPresentationTone
  ip: string
  detail: string
  checkedAt: string
  change: string
}>

function formatTime(value?: string): string {
  if (!value || !Number.isFinite(Date.parse(value))) return ''
  return new Date(value).toLocaleString(currentIntlLocale())
}

function countryName(code: string): string {
  if (!/^[A-Z]{2}$/.test(code)) return t('proxyTraffic.egress.unknownCountry')
  return `${new Intl.DisplayNames([currentIntlLocale()], { type: 'region' }).of(code) || code} · ${code}`
}

export function presentProxyEgress(enabled: boolean, health?: UpstreamProxyHealth): ProxyEgressPresentation {
  const empty = { ip: '', checkedAt: '', change: '' }
  if (!enabled) return { ...empty, label: t('proxyTraffic.egress.notChecked'), tone: 'neutral', detail: t('proxyTraffic.egress.proxyDisabled') }
  if (!health || health.state === 'checking') {
    return { ...empty, label: t('proxyTraffic.egress.checking'), tone: 'warning', detail: t('proxyTraffic.egress.checkingDetail') }
  }
  const egress = health.egress
  const last = health.lastKnownEgress
  const history = last
    ? t('proxyTraffic.egress.lastSuccess', { country: last.country_code ?? '', ip: last.ip ?? '', time: formatTime(last.checked_at) })
    : ''
  const common = {
    ip: egress?.ip || '',
    checkedAt: formatTime(egress?.checked_at || health.checkedAt),
    change: health.egressChange || ''
  }
  if (!egress?.reachable || egress.error || !egress.country_code) {
    return {
      ...common, label: egress?.ip ? t('proxyTraffic.egress.unknownCountry') : t('proxyTraffic.egress.unconfirmed'), tone: 'warning',
      detail: (egress?.error || t('proxyTraffic.egress.checkIncomplete')) + history
    }
  }
  return {
    ...common, label: countryName(egress.country_code), tone: 'success',
    detail: t('proxyTraffic.egress.sourceResult', { source: egress.source })
  }
}
