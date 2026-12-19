import * as appUi from './appUi'
import * as notificationUi from './notificationUi'
import * as phoneScreen from './phoneScreen'
import * as deviceSmsScreens from './deviceSmsScreens'
// Feature catalogs. Each module exports `ko` and `en` objects whose top-level
// keys are namespaces owned by that module only.
import * as calls from './calls'
import * as settingsMain from './settingsMain'
import * as settingsIntegrations from './settingsIntegrations'
import * as deviceOps from './deviceOps'
import * as esimPolicy from './esimPolicy'
import * as commandCenter from './commandCenter'
import * as automation from './automation'
import * as proxyTraffic from './proxyTraffic'
import * as messaging from './messaging'
import * as telegramCall from './telegramCall'
import * as ui from './ui'

type Catalog = Record<string, unknown>

const modules: Record<string, { ko: Catalog; en: Catalog }> = {
  appUi, notificationUi, phoneScreen, deviceSmsScreens, calls, settingsMain, settingsIntegrations, deviceOps, esimPolicy, commandCenter, automation, proxyTraffic, messaging, telegramCall, ui
}

function merge(locale: 'ko' | 'en'): Catalog {
  const merged: Catalog = {}
  for (const [name, mod] of Object.entries(modules)) {
    for (const [namespace, value] of Object.entries(mod[locale])) {
      if (namespace in merged) throw new Error(`duplicate i18n namespace "${namespace}" in ${name}`)
      merged[namespace] = value
    }
  }
  return merged
}

export const featureMessages = {
  ko: merge('ko'),
  en: merge('en')
}
