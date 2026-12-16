import { t } from '../i18n'
import type { PhoneDevice } from '../services/phone'
import { phoneModeCampsOnCell, phoneModeLabel } from './phoneMode'

export type PhoneModeWarning = { title: string; message: string }

export function phoneModeDisabledReason(device: PhoneDevice | undefined, mode: string): string | undefined {
  if (!device) return t('calls.modeSwitch.selectDevice')
  if ((mode === 'wifi' || mode === 'cellular') && device.software_ims_blocked) {
    return device.native_voice_unavailable_reason
      ? t('calls.modeSwitch.softwareImsBlockedReason', { reason: device.native_voice_unavailable_reason })
      : t('calls.modeSwitch.softwareImsBlocked')
  }
  if ((mode === 'volte' || mode === 'modem_voice') && device.native_voice_unavailable_reason) {
    return device.native_voice_unavailable_reason
  }
  if (mode === 'cellular' && device.cellular_ims_unavailable_reason) {
    return device.cellular_ims_unavailable_reason
  }
  if (phoneModeCampsOnCell(mode) && device.rf_lock) {
    return t('calls.modeSwitch.rfLocked')
  }
}

export function phoneModeWarning(device: PhoneDevice, mode: string): PhoneModeWarning | undefined {
  if (!phoneModeCampsOnCell(mode)) return
  const label = phoneModeLabel(mode)
  const region = device.phone_region?.toUpperCase()
  const roaming = region && region !== 'CN'
    ? t('calls.modeSwitch.roamingForeign')
    : t('calls.modeSwitch.roamingDomestic')
  const audio = mode === 'modem_voice'
    ? t('calls.modeSwitch.modemVoiceAudio')
    : ''
  return {
    title: t('calls.modeSwitch.title', { mode: label }),
    message: t('calls.modeSwitch.message', { name: device.name || device.id, id: device.id, roaming, audio })
  }
}

type ChangeOptions = {
  target: PhoneDevice
  mode: string
  current: () => PhoneDevice | undefined
  hasCall: () => boolean
  confirm: (warning: PhoneModeWarning) => Promise<unknown>
  apply: () => Promise<void>
}

export async function confirmPhoneModeChange(options: ChangeOptions): Promise<boolean> {
  const disabledReason = phoneModeDisabledReason(options.target, options.mode)
  if (disabledReason) throw new Error(disabledReason)
  const warning = phoneModeWarning(options.target, options.mode)
  if (warning) {
    try {
      await options.confirm(warning)
    } catch (error) {
      if (error === 'cancel' || error === 'close') return false
      throw error
    }
  }
  const current = options.current()
  const target = options.target
  if (!current || options.hasCall() || current.id !== target.id || current.iccid !== target.iccid
    || current.phone_mode !== target.phone_mode || current.vowifi_enabled !== target.vowifi_enabled
    || current.rf_lock !== target.rf_lock || current.software_ims_blocked !== target.software_ims_blocked
    || current.native_voice_unavailable_reason !== target.native_voice_unavailable_reason
    || current.cellular_ims_unavailable_reason !== target.cellular_ims_unavailable_reason) {
    throw new Error(t('calls.modeSwitch.stateChanged'))
  }
  await options.apply()
  return true
}
