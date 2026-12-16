import { currentIntlLocale, t } from '../i18n'

// Structured fields of a backend phone lookup. The backend sends English
// carrier/region/country text plus an ISO country code and a non-geographic
// key, so the UI can localize the country instead of echoing server text.
export type PhoneIdentityMeta = Readonly<{
  subtitle?: string
  carrier?: string
  region?: string
  country?: string
  country_code?: string
  non_geo?: string
  kind?: string
}>

// Fixed English labels the backend emits for its own built-in tables.
const SERVER_CUSTOMER_SERVICE = 'Customer service'
const SERVER_LANDLINE = 'Landline'
const SERVER_UNKNOWN_CARRIER = 'Unknown carrier'

const displayNamesCache = new Map<string, Intl.DisplayNames | null>()

function regionDisplayNames(locale: string): Intl.DisplayNames | null {
  if (!displayNamesCache.has(locale)) {
    try {
      displayNamesCache.set(locale, new Intl.DisplayNames([locale], { type: 'region' }))
    } catch {
      displayNamesCache.set(locale, null)
    }
  }
  return displayNamesCache.get(locale) ?? null
}

function nonGeoLabel(key: string): string {
  switch (key) {
    case 'toll_free': return t('calls.identity.nonGeo.toll_free')
    case 'shared_cost': return t('calls.identity.nonGeo.shared_cost')
    case 'inmarsat': return t('calls.identity.nonGeo.inmarsat')
    case 'personal': return t('calls.identity.nonGeo.personal')
    case 'satellite': return t('calls.identity.nonGeo.satellite')
    case 'network': return t('calls.identity.nonGeo.network')
    case 'international': return t('calls.identity.nonGeo.international')
    case 'premium_rate': return t('calls.identity.nonGeo.premium_rate')
    default: return ''
  }
}

// Country name in the current UI language, from the ISO code when present.
export function phoneIdentityCountry(meta: PhoneIdentityMeta): string {
  const fallback = String(meta.country || '').trim()
  const nonGeo = String(meta.non_geo || '').trim()
  if (nonGeo) return nonGeoLabel(nonGeo) || fallback
  const code = String(meta.country_code || '').trim().toUpperCase()
  if (!/^[A-Z]{2}$/.test(code)) return fallback
  const name = regionDisplayNames(currentIntlLocale())?.of(code)
  return name && name !== code ? name : fallback || code
}

function localizedLabel(value?: string): string {
  const text = String(value || '').trim()
  if (text === SERVER_CUSTOMER_SERVICE) return t('calls.identity.customerService')
  if (text === SERVER_LANDLINE) return t('calls.identity.landline')
  if (text === SERVER_UNKNOWN_CARRIER) return t('calls.identity.unknownCarrier')
  return text
}

// Subtitle such as "carrier · region · country" with the country localized.
// Identities without structured country data keep the server subtitle.
export function phoneIdentitySubtitle(meta?: PhoneIdentityMeta): string {
  if (!meta) return ''
  const serverSubtitle = String(meta.subtitle || '').trim()
  if (!meta.country_code && !meta.non_geo) return serverSubtitle
  const serverCountry = String(meta.country || '').trim()
  const country = phoneIdentityCountry(meta)
  const region = String(meta.region || '').trim()
  const parts = [
    localizedLabel(meta.carrier),
    region && region === serverCountry ? country : localizedLabel(region),
    country
  ]
  const seen = new Set<string>()
  const out: string[] = []
  for (const part of parts) {
    if (!part || seen.has(part)) continue
    seen.add(part)
    out.push(part)
  }
  return out.join(' · ') || serverSubtitle
}
