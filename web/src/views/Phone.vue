<script setup lang="ts">
import PhoneMcpConnection from '../components/phone/PhoneMcpConnection.vue'
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { DeleteIcon, Grid3x3Icon, LockIcon, MicIcon, MicOffIcon, PauseIcon, PhoneIcon, PhoneOffIcon, PlayIcon, UserPlusIcon, Volume2Icon, XIcon } from '@lucide/vue'
import PhoneAudioSettings from '../components/phone/PhoneAudioSettings.vue'
import PageHeader from '../components/PageHeader.vue'
import { Button } from '../components/ui/button'
import { message } from '../components/ui/message'
import { MessageBox } from '../components/ui/message-box'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '../components/ui/select'
import { Switch } from '../components/ui/switch'
import { ToggleGroup, ToggleGroupItem } from '../components/ui/toggle-group'
import { t } from '../i18n'
import PhoneCallHistory from '../components/PhoneCallHistory.vue'
import PhoneContactsPanel from '../components/PhoneContactsPanel.vue'
import PhoneDialPad from '../components/PhoneDialPad.vue'
import type { PhoneCall, PhoneDevice } from '../services/phone'
import { phoneService } from '../services/phone'
import { devicesService } from '../services/devices'
import { usePhoneStore } from '../stores/phone'
import { usePhoneIdentity } from '../composables/usePhoneIdentity'
import { usePhoneDeviceSelection } from '../composables/usePhoneDeviceSelection'
import { phoneContactsService } from '../services/phone-contacts'
import { dialNumberError, formatCallDuration, phoneCallStatusLabel, phoneErrorMessage } from '../utils/phone'
import { confirmPhoneModeChange, phoneModeDisabledReason } from '../utils/phoneModeSwitch'

const phone = usePhoneStore()
const identities = usePhoneIdentity()
const { selectedDevice, rememberDevice } = usePhoneDeviceSelection({
  devices: () => phone.devices,
  isReady: isDeviceReady,
  storage: () => window.localStorage,
  onStorageError: () => message.warning(t('phoneScreen.storageError'))
})
const callee = ref('')
const action = ref('')
const keypadVisible = ref(false)
const lastDTMF = ref('')

const call = computed(() => phone.currentCall)
const callEnding = computed(() => call.value ? phone.isCallEnding(call.value.call_id) : false)
const connected = computed(() => call.value?.status === 'connected')
const handsetStatus = computed(() => {
  if (phone.mediaReady) {
    return phone.mediaMode === 'listen-only'
      ? t('phoneScreen.listenOnlyConnected')
      : t('phoneScreen.twoWayConnected')
  }
  if (phone.mediaState === 'requesting' || phone.mediaState === 'connecting') {
    return t('phoneScreen.audioConnecting')
  }
  if (!call.value && phone.mediaState === 'idle') return t('phoneScreen.audioIdle')
  return t('phoneScreen.audioDisconnected')
})
const modemCall = computed(() => call.value?.call_id.startsWith('modemvoice-') === true)
const incoming = computed(() => call.value?.direction === 'inbound'
  && (call.value.status === 'ringing' || call.value.status === 'waiting')
  && !call.value.read_only)
const waitingCall = computed(() => phone.calls.find((item) =>
  item.status === 'waiting' && item.call_id !== call.value?.call_id))
const selected = computed(() => phone.devices.find((device) => device.id === selectedDevice.value))
const calleeError = computed(() => dialNumberError(callee.value, selected.value?.phone_region))
// Rendered in a fixed one-line slot so the dial pad never shifts while
// the number's country and carrier resolve.
const calleeHint = computed(() => {
  const subtitle = identities.subtitleFor(callee.value, selectedDevice.value)
  return subtitle ? `${identities.titleFor(callee.value, selectedDevice.value)} · ${subtitle}` : ''
})
const canPlaceCall = computed(() => !!callee.value && !calleeError.value
  && !!selected.value
  && !selectedModeBlocked.value
  && (isDeviceReady(selected.value) || selected.value.phone_mode === 'cellular' || selected.value.phone_mode === 'volte')
  && !isDeviceBusy(selected.value))
watch(call, (current) => {
  if (!current || current.status !== 'connected') keypadVisible.value = false
  if (current?.peer) void identities.resolve(current.peer, current.device_id)
  if (waitingCall.value?.peer) void identities.resolve(waitingCall.value.peer, waitingCall.value.device_id)
})
watch(() => phone.history.map((item) => `${item.device_id}\u0000${item.peer}`).join('|'), () => {
  for (const record of phone.history) {
    if (record.peer) void identities.resolve(record.peer, record.device_id)
  }
}, { immediate: true })
watch([callee, selectedDevice], ([value, deviceId]) => {
  if (value && !dialNumberError(value, selected.value?.phone_region)) void identities.resolve(value, deviceId)
})

onMounted(async () => {
  if (!phone.initialized) await phone.initialize()
  else {
    try { await phone.refreshDevices() }
    catch (error) { phone.error = phoneErrorMessage(error, t('calls.store.loadFailed')) }
    await phone.syncActiveCalls()
  }
})

const statusAbort = new AbortController()
let statusPending = false
let modeRevision = 0
let pollError = ''
const statusTimer = window.setInterval(async () => {
  const device = selected.value
  // Modem voice, and a software IMS start that answered 202 and is still
  // connecting: the connection result arrives through these refreshes.
  // Cellular on_demand starts only for a call and airplane mode stays idle;
  // neither is polled.
  const softwareIMS = (device?.phone_mode || 'wifi') === 'wifi'
    || (device?.phone_mode === 'cellular' && device.data_strategy === 'always' && device.network_enabled === true)
  const connecting = device?.vowifi_enabled === true && softwareIMS && !isDeviceReady(device)
  if ((device?.phone_mode !== 'modem_voice' && !connecting) || statusPending || modePending.value) return
  statusPending = true
  const revision = modeRevision
  try {
    const devices = await phoneService.devices(statusAbort.signal)
    if (!statusAbort.signal.aborted && !modePending.value && revision === modeRevision) {
      phone.devices = devices
      if (pollError && phone.error === pollError) phone.clearError()
      pollError = ''
    }
  } catch (error) {
    if (!statusAbort.signal.aborted && !modePending.value && revision === modeRevision) {
      pollError = phoneErrorMessage(error, t('phoneScreen.refreshError'))
      phone.error = pollError
    }
  } finally { statusPending = false }
}, 2_000)
onUnmounted(() => { window.clearInterval(statusTimer); statusAbort.abort() })

function isDeviceReady(device: PhoneDevice) {
  if (device.phone_mode === 'volte') {
    if (device.native_volte?.voice_indications_ready === false) return false
    return device.voice.ready === true || device.native_volte?.ims_registered === true
      || device.native_volte?.phase === 'registered'
  }
  return device.voice.ready === true || device.voice.registered === true
}

function isDeviceBusy(device: PhoneDevice) {
  return phone.calls.some((item) => item.device_id === device.id)
}

function deviceModeLabel(device?: PhoneDevice) {
  if (device?.phone_mode === 'modem_voice') return t('phoneScreen.modemVoice')
  if (device?.phone_mode === 'volte') return 'VoLTE'
  return device?.phone_mode === 'cellular' ? t('phoneScreen.cellularData') : 'WiFi calling'
}

function deviceStatus(device?: PhoneDevice) {
  if (!device) return t('phoneScreen.noDeviceSelected')
  if (isDeviceBusy(device)) return t('phoneScreen.deviceBusy')
  if ((device.native_voice_unavailable_reason || device.cellular_ims_unavailable_reason)
    && phoneModeDisabledReason(device, device.phone_mode || 'wifi')) {
    return t('phoneScreen.modeUnavailable')
  }
  const mode = deviceModeLabel(device)
  if (device.phone_mode === 'modem_voice') {
    if (device.voice.phase === 'restarting') return `${mode} · ${t('phoneScreen.modemRestarting')}`
    if (device.voice.last_error) return `${mode} · ${t('phoneScreen.preparationFailed')}`
    if (device.voice.phase === 'preparing') return `${mode} · ${t('phoneScreen.preparingAudio')}`
    return `${mode} · ${device.voice.ready ? t('phoneScreen.ready') : t('phoneScreen.notReady')}`
  }
  if (device.phone_mode === 'volte' && device.native_volte?.voice_indications_ready === false) {
    return `${mode} · ${t('phoneScreen.callStatusNotReady')}`
  }
  if (isDeviceReady(device) || device.vowifi_active) return `${mode} · ${t('phoneScreen.ready')}`
  if (device.phone_mode === 'volte' && device.vowifi_enabled) {
    if (device.native_volte?.ims_registered || device.native_volte?.phase === 'registered') return `${mode} · ${t('phoneScreen.imsRegistered')}`
    if (device.native_volte?.phase === 'registering') return `${mode} · ${t('phoneScreen.imsRegistering')}`
    if (device.native_volte?.phase === 'failed') return `${mode} · ${t('phoneScreen.failed')}`
    if (device.native_volte?.reboot_required) return `${mode} · ${t('phoneScreen.modemRestartRequired')}`
    if (device.native_volte?.last_error) return `${mode} · ${device.native_volte.last_error}`
    return `${mode} · ${t('phoneScreen.connecting')}`
  }
  if (device.phone_mode === 'cellular' && device.vowifi_enabled) {
    if (!device.network_enabled && device.data_strategy !== 'always') return `${mode} · ${t('phoneScreen.registeredWithoutData')}`
    return device.data_strategy === 'always' ? `${mode} · ${t('phoneScreen.connecting')}` : `${mode} · ${t('phoneScreen.dataDuringCalls')}`
  }
  if (device.vowifi_enabled) return `${mode} · ${t('phoneScreen.connecting')}`
  return `${mode} · ${t('phoneScreen.notEnabled')}`
}

const selectedMode = computed(() => {
  const mode = selected.value?.phone_mode
  if (mode === 'cellular' || mode === 'volte' || mode === 'modem_voice') return mode
  return 'wifi'
})
const selectedDeviceModeReasons = computed(() => [
  selected.value?.native_voice_unavailable_reason,
  selected.value?.cellular_ims_unavailable_reason
].filter(Boolean).join(' · '))
const selectedModeBlocked = computed(() => selectedDeviceModeReasons.value
  ? phoneModeDisabledReason(selected.value, selectedMode.value)
  : undefined)
const selectedStrategy = computed(() => selected.value?.data_strategy === 'always' ? 'always' : 'on_demand')
const modePending = ref(false)

function lebaraIdentityBusy(device?: PhoneDevice) {
  const status = device?.lebara_identity_status
  return status === 'recovering' || status === 'waiting_identity'
}

async function retryLebaraIdentity() {
  const iccid = selected.value?.lebara_identity_iccid || selected.value?.iccid
  if (!selectedDevice.value || !iccid || modePending.value) return
  modePending.value = true
  modeRevision++
  phone.clearError()
  try {
    const result = await devicesService.recoverLebaraIdentity(selectedDevice.value, iccid)
    if (!result.ok) throw new Error(result.error?.message || t('phoneScreen.ukIdentityRecoveryError'))
    await phone.refresh()
    message.success(t('phoneScreen.ukIdentityRecoveryStarted'))
  } catch (error) {
    phone.error = phoneErrorMessage(error, t('phoneScreen.ukIdentityRecoveryError'))
  } finally {
    modePending.value = false
  }
}

// A failed enable can still have saved the policy (old task exiting,
// superseded, start error): reload the devices in the background to show it.
function voWiFiChangeError(result: { error?: { message?: string } }, fallback: string) {
  const revision = modeRevision
  void phoneService.devices(statusAbort.signal).then((devices) => {
    if (revision === modeRevision) phone.devices = devices
  }).catch(() => undefined)
  return new Error(result.error?.message || fallback)
}

async function toggleWifiCalling(rawVal: string | number | boolean) {
  const enabled = rawVal === true
  if (!selectedDevice.value || !!call.value || modePending.value) return
  if (enabled === (selected.value?.vowifi_enabled === true)) return
  modePending.value = true
  modeRevision++
  phone.clearError()
  try {
    const result = enabled
      ? await devicesService.enableVoWiFi(selectedDevice.value, {
          mode: 'wifi',
          data_strategy: selectedStrategy.value
        })
      : await devicesService.disableVoWiFi(selectedDevice.value)
    if (!result.ok) throw voWiFiChangeError(result, enabled ? t('phoneScreen.wifiEnableError') : t('phoneScreen.wifiDisableError'))
    await phone.refresh()
    if (enabled && typeof result.data === 'object' && result.data.pending) {
      message.info(t('phoneScreen.wifiEnabledConnecting'))
    } else {
      message.success(enabled ? t('phoneScreen.wifiEnabled') : t('phoneScreen.wifiDisabled'))
    }
  } catch (error) {
    phone.error = phoneErrorMessage(error, enabled ? t('phoneScreen.wifiEnableError') : t('phoneScreen.wifiDisableError'))
  } finally {
    modePending.value = false
  }
}

async function changePhoneMode(mode: unknown) {
  if (typeof mode !== 'string') return
  if (!selected.value || !!call.value || modePending.value) return
  const target = { ...selected.value }
  const strategy = selectedStrategy.value
  const disabledReason = phoneModeDisabledReason(target, mode)
  if (disabledReason) {
    message.warning(disabledReason)
    return
  }
  if (mode === selectedMode.value) {
    if (mode === 'wifi') return
    if (selected.value && (isDeviceReady(selected.value) || selected.value.vowifi_active)) return
  }
  modePending.value = true
  modeRevision++
  phone.clearError()
  try {
    let connecting = false
    const changed = await confirmPhoneModeChange({
      target, mode, current: () => selected.value, hasCall: () => !!call.value,
      confirm: ({ title, message }) => MessageBox.confirm(message, title, {
        confirmButtonText: t('phoneScreen.confirmSwitch'), cancelButtonText: t('phoneScreen.keepCurrentMode'), type: 'warning',
        distinguishCancelAndClose: true, closeOnClickModal: false
      }),
      apply: async () => {
        const result = await devicesService.enableVoWiFi(target.id, { mode, data_strategy: strategy })
        if (!result.ok) throw voWiFiChangeError(result, t('phoneScreen.modeChangeError'))
        connecting = result.data.pending
      }
    })
    if (!changed) return
    await phone.refresh()
    if (mode === 'cellular' && connecting) {
      message.info(t('phoneScreen.cellularSwitchedConnecting'))
    } else if (mode === 'cellular') {
      message.success(t('phoneScreen.cellularSwitched'))
    } else if (mode === 'modem_voice') {
      message.success(t('phoneScreen.modemSelected'))
    } else if (mode === 'volte') {
      message.success(t('phoneScreen.volteSwitched'))
    } else {
      if (connecting) {
        message.info(t('phoneScreen.wifiSwitchedConnecting'))
      } else {
        message.success(t('phoneScreen.wifiSwitched'))
      }
    }
  } catch (error) {
    phone.error = phoneErrorMessage(error, t('phoneScreen.modeChangeError'))
  } finally {
    modePending.value = false
  }
}

async function changeDataStrategy(strategy: string) {
  if (!selectedDevice.value || !!call.value || modePending.value) return
  modePending.value = true
  modeRevision++
  phone.clearError()
  try {
    const result = await devicesService.enableVoWiFi(selectedDevice.value, {
      mode: 'cellular',
      data_strategy: strategy
    })
    if (!result.ok) throw voWiFiChangeError(result, t('phoneScreen.dataStrategyError'))
    await phone.refresh()
    const notice = strategy === 'always'
      ? t('phoneScreen.dataAlwaysChanged')
      : t('phoneScreen.dataOnDemandChanged')
    if (result.data.pending) {
      message.info(t('phoneScreen.dataStrategyConnecting', { notice }))
    } else {
      message.success(notice)
    }
  } catch (error) {
    phone.error = phoneErrorMessage(error, t('phoneScreen.dataStrategyError'))
  } finally {
    modePending.value = false
  }
}

function appendDigit(digit: string) {
  if (connected.value && keypadVisible.value) {
    void sendDTMF(digit)
    return
  }
  if (digit === '+') {
    if (!callee.value) callee.value = '+'
    return
  }
  if (callee.value.length < (callee.value.startsWith('+') ? 33 : 32)) callee.value += digit
}

function eraseDigit() {
  callee.value = callee.value.slice(0, -1)
}

async function runAction(name: string, failure: string, task: () => Promise<unknown>, success?: string) {
  if (action.value) return
  action.value = name
  phone.clearError()
  try {
    await task()
    if (success) message.success(success)
  } catch (error) {
    phone.error = phoneErrorMessage(error, failure)
  } finally {
    action.value = ''
  }
}

async function savePeerContact(number?: string) {
  const peer = String(number || '').trim()
  if (!peer) return
  const deviceId = call.value?.device_id || selectedDevice.value
  const current = identities.identityFor(peer, deviceId)
  try {
    const { value } = await MessageBox.prompt(t('phoneScreen.contactPrompt'), t('phoneScreen.addContact'), {
      confirmButtonText: t('phoneScreen.save'),
      cancelButtonText: t('phoneScreen.cancel'),
      inputPlaceholder: t('phoneScreen.contactName'),
      inputValue: current?.name || '',
      inputValidator: (v) => !!String(v || '').trim() || t('phoneScreen.contactNameRequired')
    })
    const ident = await phoneContactsService.save({
      number: peer,
      name: String(value).trim(),
      deviceId,
      contactId: current?.contact_id
    })
    identities.upsertLocal(ident, peer, deviceId)
    message.success(t('phoneScreen.contactSaved'))
  } catch (error) {
    if (error === 'cancel' || error === 'close') return
    message.error(error instanceof Error ? error.message : t('phoneScreen.contactSaveError'))
  }
}

function enableMedia() {
  return runAction('enable-media', t('phoneScreen.enableMediaError'), () => phone.enableMedia(), t('phoneScreen.mediaEnabled'))
}

function enableListenOnlyMedia() {
  return runAction('restore-listen-only', t('phoneScreen.restoreListenOnlyError'), () => phone.enableListenOnlyMedia(), t('phoneScreen.listenOnlyRestored'))
}

function startListenOnlyCall() {
  if (!canPlaceCall.value) return
  if (selected.value?.phone_mode === 'cellular') {
    return runAction('listen-only-call', t('phoneScreen.listenOnlyCallError'), async () => {
      const confirmed = await MessageBox.confirm(
        selected.value?.network_enabled
          ? t('phoneScreen.cellularDataConfirm')
          : t('phoneScreen.temporaryDataConfirm'),
        t('phoneScreen.dataCallWarning'),
        { confirmButtonText: t('phoneScreen.continueDialing'), cancelButtonText: t('phoneScreen.cancel'), type: 'warning' }
      ).then(() => true).catch(() => false)
      if (!confirmed) return
      return phone.startListenOnlyCall(selectedDevice.value, callee.value)
    })
  }
  return runAction('listen-only-call', t('phoneScreen.listenOnlyCallError'), () => phone.startListenOnlyCall(selectedDevice.value, callee.value))
}

function startTwoWayCall() {
  if (!canPlaceCall.value || !phone.secureContext) return
  if (selected.value?.phone_mode === 'cellular') {
    return runAction('two-way-call', t('phoneScreen.twoWayCallError'), async () => {
      const confirmed = await MessageBox.confirm(
        selected.value?.network_enabled
          ? t('phoneScreen.cellularDataConfirm')
          : t('phoneScreen.temporaryDataConfirm'),
        t('phoneScreen.dataCallWarning'),
        { confirmButtonText: t('phoneScreen.continueDialing'), cancelButtonText: t('phoneScreen.cancel'), type: 'warning' }
      ).then(() => true).catch(() => false)
      if (!confirmed) return
      return phone.startCall(selectedDevice.value, callee.value)
    })
  }
  return runAction('two-way-call', t('phoneScreen.twoWayCallError'), () => phone.startCall(selectedDevice.value, callee.value))
}

function answerCall(current: PhoneCall) {
  return runAction('answer-with-microphone', t('phoneScreen.answerWithMicrophoneError'), () => phone.answer(current))
}

function answerListenOnly(current: PhoneCall) {
  return runAction('answer-listen-only', t('phoneScreen.answerListenOnlyError'), () => phone.answerListenOnly(current))
}

function rejectCall(current: PhoneCall) {
  return runAction('reject', t('phoneScreen.rejectError'), () => phone.reject(current))
}

function hangup(current: PhoneCall) {
  return runAction('hangup', t('phoneScreen.hangupError'), () => phone.hangup(current), t('phoneScreen.hangupRequested'))
}

function toggleHold() {
  const held = call.value?.held
  return runAction(held ? 'resume' : 'hold', held ? t('phoneScreen.resumeError') : t('phoneScreen.holdError'), () => phone.toggleHold())
}

function takeOver(current: PhoneCall, mode: 'listen-only' | 'two-way') {
  const listenOnly = mode === 'listen-only'
  return runAction(
    listenOnly ? 'take-over-listen-only' : 'take-over-two-way',
    listenOnly ? t('phoneScreen.takeOverListenOnlyError') : t('phoneScreen.takeOverTwoWayError'),
    () => phone.takeOver(current, mode),
    listenOnly ? t('phoneScreen.takeOverListenOnlySuccess') : t('phoneScreen.takeOverTwoWaySuccess')
  )
}

async function sendDTMF(digit: string) {
  if (!connected.value) return
  try {
    await phone.sendDTMF(digit)
    lastDTMF.value = digit
  } catch (error) {
    phone.error = phoneErrorMessage(error, t('phoneScreen.dtmfError'))
  }
}
</script>

<template>
  <div class="app-page phone-page">
    <PageHeader :title="t('phone.title')" :subtitle="t('phone.subtitle')">
      <template #actions>
        <PhoneAudioSettings />
        <PhoneMcpConnection />
        <span class="media-state" :class="`is-${phone.mediaState}`" role="status">
          <span aria-hidden="true" />{{ handsetStatus }}
        </span>
      </template>
    </PageHeader>

    <section v-if="!phone.secureContext" class="security-notice" role="alert">
      <div class="notice-icon"><LockIcon class="size-4" aria-hidden="true" /></div>
      <div>
        <strong>{{ t('phoneScreen.microphoneHttpsTitle') }}</strong>
        <p>{{ t('phoneScreen.microphoneHttpsDescription') }}</p>
      </div>
    </section>

    <div v-if="phone.error || phone.eventError" class="phone-error" role="alert">
      <span>{{ phone.error || phone.eventError }}</span>
      <button type="button" :aria-label="t('phoneScreen.dismissError')" @click="phone.clearError(); phone.eventError = ''"><XIcon aria-hidden="true" /></button>
    </div>

    <div class="phone-grid">
      <section class="phone-console" aria-labelledby="phone-console-title">
        <header class="console-header">
          <h2 id="phone-console-title">{{ call ? t('phoneScreen.currentCall') : t('phoneScreen.dial') }}</h2>
          <div class="device-selector">
            <label for="phone-device">{{ t('phoneScreen.voiceDevice') }}</label>
            <Select
              v-model="selectedDevice"
              :disabled="!!call || modePending"
              @change="rememberDevice"
            >
              <SelectTrigger
                id="phone-device"
                class="phone-device-trigger"
                :aria-label="t('phoneScreen.voiceDevice')"
              >
                <SelectValue :placeholder="t('phoneScreen.selectVoiceDevice')" />
              </SelectTrigger>
              <SelectContent class="phone-device-dropdown">
                <SelectItem v-if="!phone.devices.length" value="">{{ t('phoneScreen.noDevices') }}</SelectItem>
                <SelectItem
                  v-for="device in phone.devices"
                  :key="device.id"
                  :value="device.id"
                  :disabled="isDeviceBusy(device)"
                >{{ `${device.name || device.id} · ${deviceStatus(device)}` }}</SelectItem>
              </SelectContent>
            </Select>
          </div>
        </header>

        <div v-if="phone.loading" class="console-loading" role="status">{{ t('phoneScreen.loadingCallStatus') }}</div>

        <div v-else-if="call" class="active-call">
          <div class="call-identity">
            <strong>{{ identities.titleFor(call.peer, call.device_id) }}</strong>
            <p v-if="identities.identityFor(call.peer, call.device_id)?.name" class="call-number">{{ identities.identityFor(call.peer, call.device_id)?.display_number }}</p>
            <p v-if="identities.subtitleFor(call.peer, call.device_id)" class="call-attribution">{{ identities.subtitleFor(call.peer, call.device_id) }}</p>
            <p>{{ phoneCallStatusLabel(call, callEnding) }} · {{ formatCallDuration(call, phone.now) }}</p>
            <p v-if="waitingCall" class="call-waiting-hint">{{ t('phoneScreen.waitingCall', { caller: identities.titleFor(waitingCall.peer, waitingCall.device_id) }) }}</p>
          </div>

          <div v-if="incoming" class="incoming-actions">
            <button type="button" class="incoming-button is-reject" :disabled="!!action" @click="rejectCall(call)">
              <PhoneOffIcon class="size-4" aria-hidden="true" /><span>{{ t('phoneScreen.reject') }}</span>
            </button>
            <button
              type="button"
              class="incoming-button"
              :class="{ 'is-primary': !phone.secureContext }"
              :disabled="!!action"
              :title="t('phoneScreen.listenOnlyTooltip')"
              @click="answerListenOnly(call)"
            >
              <Volume2Icon class="size-4" aria-hidden="true" /><span>{{ t('phoneScreen.answerListenOnly') }}</span><small>{{ t('phoneScreen.otherPartyCannotHear') }}</small>
            </button>
            <button
              type="button"
              class="incoming-button is-primary"
              :disabled="!!action || !phone.secureContext"
              :title="t('phoneScreen.microphoneTooltip')"
              @click="answerCall(call)"
            >
              <PhoneIcon class="size-4" aria-hidden="true" /><span>{{ t('phoneScreen.answerWithMicrophone') }}</span>
            </button>
          </div>

          <div v-else-if="call.read_only" class="takeover-panel">
            <strong>{{ t('phoneScreen.takeOverTitle') }}</strong>
            <p>{{ t('phoneScreen.takeOverDescription') }}</p>
            <div class="restore-actions">
              <button type="button" class="restore-button" :disabled="!!action || callEnding" @click="takeOver(call, 'listen-only')">
                <Volume2Icon class="size-4" aria-hidden="true" />{{ t('phoneScreen.takeOverListenOnly') }}
              </button>
              <button type="button" class="restore-button" :disabled="!!action || callEnding || !phone.secureContext" @click="takeOver(call, 'two-way')">
                <MicIcon class="size-4" aria-hidden="true" />{{ t('phoneScreen.takeOverTwoWay') }}
              </button>
            </div>
          </div>

          <template v-else>
            <div class="call-controls" role="group" :aria-label="t('phoneScreen.callControls')">
              <button
                type="button"
                class="control-button"
                :disabled="callEnding || !phone.mediaReady || phone.mediaMode !== 'two-way'"
                :aria-pressed="phone.muted"
                @click="phone.toggleMute"
              >
                <Volume2Icon v-if="phone.mediaMode === 'listen-only'" class="size-4" aria-hidden="true" />
                <MicOffIcon v-else-if="phone.muted" class="size-4" aria-hidden="true" />
                <MicIcon v-else class="size-4" aria-hidden="true" />
                <span>{{ phone.mediaMode === 'listen-only' ? t('phoneScreen.listenOnlyMode') : phone.muted ? t('phoneScreen.unmute') : t('phoneScreen.mute') }}</span>
              </button>
              <button
                type="button"
                class="control-button"
                :disabled="!!action || callEnding || !connected || call.read_only || modemCall"
                :aria-pressed="!!call.held"
                @click="toggleHold"
              >
                <PlayIcon v-if="call.held" class="size-4" aria-hidden="true" />
                <PauseIcon v-else class="size-4" aria-hidden="true" />
                <span>{{ call.held ? t('phoneScreen.resume') : t('phoneScreen.hold') }}</span>
              </button>
              <button
                type="button"
                class="control-button"
                :disabled="!phone.canSendDTMF"
                :aria-pressed="keypadVisible"
                @click="keypadVisible = !keypadVisible"
              >
                <Grid3x3Icon class="size-4" aria-hidden="true" /><span>{{ t('phoneScreen.keypad') }}</span>
              </button>
              <button type="button" class="control-button is-hangup" :disabled="!!action || callEnding" @click="hangup(call)">
                <PhoneOffIcon class="size-4" aria-hidden="true" /><span>{{ action === 'hangup' || callEnding ? t('phoneScreen.hangingUp') : t('phoneScreen.hangup') }}</span>
              </button>
            </div>

            <div v-if="!phone.mediaReady" class="restore-actions">
              <button
                type="button"
                class="restore-button"
                :disabled="!!action || callEnding"
                @click="enableListenOnlyMedia"
              >
                <Volume2Icon class="size-4" aria-hidden="true" />{{ t('phoneScreen.restoreListenOnlyCountdown') }}
              </button>
              <button
                type="button"
                class="restore-button"
                :disabled="!!action || callEnding || !phone.secureContext"
                @click="enableMedia"
              >
                <MicIcon class="size-4" aria-hidden="true" />{{ t('phoneScreen.restoreTwoWay') }}
              </button>
            </div>

            <div v-else-if="phone.mediaMode === 'listen-only'" class="listen-only-panel" role="status">
              <div>
                <strong>{{ t('phoneScreen.listenOnlyMode') }}</strong>
                <p>{{ t('phoneScreen.listenOnlyDescription') }}</p>
              </div>
              <button
                type="button"
                class="secondary-button"
                :disabled="!!action || callEnding || !phone.secureContext"
                @click="enableMedia"
              >
                <MicIcon class="size-4" aria-hidden="true" />{{ phone.secureContext ? t('phoneScreen.enableMicrophone') : t('phoneScreen.microphoneAvailableOnHttps') }}
              </button>
            </div>

            <div v-if="connected && keypadVisible" class="active-keypad">
              <p aria-live="polite">{{ lastDTMF ? t('phoneScreen.sendDtmfDigit', { digit: lastDTMF }) : t('phoneScreen.sendDtmf') }}</p>
              <PhoneDialPad :disabled="!!action || !phone.canSendDTMF" @digit="appendDigit" />
            </div>
          </template>

          <dl class="call-meta">
            <div><dt>{{ t('phoneScreen.device') }}</dt><dd>{{ call.device_id }}</dd></div>
            <div><dt>Codec</dt><dd>{{ call.codec || t('phoneScreen.negotiating') }}</dd></div>
            <div>
              <dt>{{ t('phoneScreen.media') }}</dt>
              <dd>{{ phone.mediaReady
                ? phone.mediaMode === 'listen-only' ? t('phoneScreen.listenOnly') : t('phoneScreen.twoWay')
                : call.read_only ? t('phoneScreen.controlledElsewhere') : t('phoneScreen.waitingToRestore') }}</dd>
            </div>
          </dl>
          <button type="button" class="contact-save" :disabled="!call.peer" @click="savePeerContact(call.peer)">
            <UserPlusIcon class="size-4" aria-hidden="true" />{{ identities.identityFor(call.peer, call.device_id)?.name ? t('phoneScreen.editContact') : t('phoneScreen.addContact') }}
          </button>
        </div>

        <div v-else class="dialer">
          <div class="selected-device-status" :class="{ 'is-ready': selected && isDeviceReady(selected) }">
            {{ deviceStatus(selected) }}
          </div>

          <div class="number-field">
            <div class="number-field-heading">
              <label for="callee">{{ t('phoneScreen.phoneNumber') }}</label>
              <button
                type="button"
                :disabled="!!callee"
                :aria-label="t('phoneScreen.insertPlus')"
                @click="appendDigit('+')"
              >+</button>
            </div>
            <div class="number-input">
              <input
                id="callee"
                v-model.trim="callee"
                type="tel"
                inputmode="tel"
                maxlength="33"
                autocomplete="tel"
                :placeholder="t('phoneScreen.enterNumber')"
                :aria-invalid="!!calleeError"
                :aria-describedby="calleeError ? 'callee-error' : undefined"
              />
              <button type="button" :aria-label="t('phoneScreen.removeLastDigit')" :disabled="!callee" @click="eraseDigit">
                <DeleteIcon class="size-5" aria-hidden="true" />
              </button>
            </div>
            <small v-if="calleeError" id="callee-error" role="alert" class="callee-status" :title="calleeError">{{ calleeError }}</small>
            <small v-else class="callee-status callee-hint" :title="calleeHint || undefined">{{ calleeHint }}</small>
          </div>

          <PhoneDialPad allow-plus :plus-disabled="!!callee" @digit="appendDigit" />

          <div class="call-mode-actions" role="group" :aria-label="t('phoneScreen.callModes')">
            <button
              type="button"
              class="dial-button"
              :class="{ 'is-primary': !phone.secureContext }"
              :disabled="!canPlaceCall || !!action"
              :title="t('phoneScreen.listenOnlyTooltip')"
              @click="startListenOnlyCall"
            >
              <Volume2Icon class="size-4" aria-hidden="true" />{{ action === 'listen-only-call' ? t('phoneScreen.calling') : t('phoneScreen.listenOnlyCall') }}
            </button>
            <button
              type="button"
              class="dial-button is-primary"
              :disabled="!canPlaceCall || !!action || !phone.secureContext"
              :title="t('phoneScreen.microphoneTooltip')"
              @click="startTwoWayCall"
            >
              <PhoneIcon class="size-4" aria-hidden="true" />{{ action === 'two-way-call' ? t('phoneScreen.calling') : t('phoneScreen.twoWayCall') }}
            </button>
          </div>
          <p class="call-mode-help">
            {{ phone.secureContext
              ? t('phoneScreen.callModeHelp')
              : t('phoneScreen.listenOnlyCallHelp') }}
          </p>
        </div>

        <section v-if="selectedDevice" class="phone-mode-settings" :aria-label="t('phoneScreen.voiceDevice')">
          <ToggleGroup
            type="single"
            required
            variant="outline"
            :spacing="1"
            class="phone-mode-group"
            :model-value="selectedMode"
            :aria-label="t('phoneScreen.voiceDevice')"
            :disabled="!!call || modePending"
            @update:model-value="changePhoneMode"
          >
            <ToggleGroupItem value="wifi" class="phone-mode-option" :disabled="!!phoneModeDisabledReason(selected, 'wifi')" :title="phoneModeDisabledReason(selected, 'wifi')">{{ t('dashboard.wifiCalling') }}</ToggleGroupItem>
            <ToggleGroupItem value="cellular" class="phone-mode-option" :disabled="!!phoneModeDisabledReason(selected, 'cellular')" :title="phoneModeDisabledReason(selected, 'cellular')">{{ t('phoneScreen.cellularData') }}</ToggleGroupItem>
            <ToggleGroupItem value="volte" class="phone-mode-option" :disabled="!!phoneModeDisabledReason(selected, 'volte')" :title="phoneModeDisabledReason(selected, 'volte')">VoLTE</ToggleGroupItem>
            <ToggleGroupItem value="modem_voice" class="phone-mode-option" :disabled="!!phoneModeDisabledReason(selected, 'modem_voice')" :title="phoneModeDisabledReason(selected, 'modem_voice')">{{ t('phoneScreen.modemVoice') }}</ToggleGroupItem>
          </ToggleGroup>
          <Select
            v-if="selectedMode === 'cellular' && !selectedModeBlocked"
            :model-value="selectedStrategy"
            :disabled="!!call || modePending"
            @change="(val) => { if (typeof val === 'string') void changeDataStrategy(val) }"
          >
            <SelectTrigger class="phone-data-strategy" :aria-label="t('phoneScreen.cellularData')">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="on_demand">{{ t('phoneScreen.dataDuringCalls') }}</SelectItem>
              <SelectItem value="always">{{ t('phoneScreen.dataAlways') }}</SelectItem>
            </SelectContent>
          </Select>
          <p v-if="selectedDeviceModeReasons" class="phone-mode-hint" role="status">
            {{ selectedModeBlocked || selectedDeviceModeReasons }}
          </p>
          <p v-if="selectedMode === 'cellular' && !selectedModeBlocked" class="phone-mode-hint">
            {{ selected?.network_enabled
              ? (selectedStrategy === 'always' ? t('phoneScreen.dataEnabledAlwaysHint') : t('phoneScreen.dataEnabledOnDemandHint'))
              : t('phoneScreen.dataDisabledHint') }}
          </p>
          <div v-if="selectedMode === 'modem_voice' && !selectedModeBlocked" class="phone-mode-hint" role="status" aria-live="polite">
            <p>{{ t('phoneScreen.modemVoiceHint') }} {{ t('phoneScreen.keypadAfterConnect') }}</p>
            <p v-if="selected?.voice.last_error" class="phone-mode-hint is-warn" role="alert">{{ selected.voice.last_error }}</p>
            <Button v-if="selected?.voice.phase === 'failed'" variant="outline" :loading="modePending" :disabled="!!call" @click="void changePhoneMode('modem_voice')">{{ t('phoneScreen.retryPreparation') }}</Button>
          </div>
          <p v-if="selectedMode === 'volte' && !selectedModeBlocked" class="phone-mode-hint">
            {{ selected?.software_ims_blocked
              ? t('phoneScreen.volteSimHint')
              : selected?.native_volte?.uac_unusable
                ? t('phoneScreen.volteUacUnusableHint')
                : selected?.native_volte?.reboot_required
                  ? t('phoneScreen.volteUacRebootHint')
                  : t('phoneScreen.volteHint') }}
          </p>
          <div
            v-show="selectedMode === 'wifi'"
            class="phone-wifi-calling-switch"
          >
            <span>
              {{ t('phoneScreen.enable') }}
              <small>{{
                selected?.vowifi_enabled
                  ? (selected.vowifi_active || isDeviceReady(selected) ? t('phoneScreen.wifiActiveHint') : t('phoneScreen.wifiRegisteringHint'))
                  : t('phoneScreen.wifiSwitchHint')
              }}</small>
            </span>
            <Switch
              :model-value="selected?.vowifi_enabled === true"
              :disabled="!!call || modePending || lebaraIdentityBusy(selected) || (!!selectedModeBlocked && !selected?.vowifi_enabled)"
              :loading="modePending || lebaraIdentityBusy(selected)"
              :aria-label="t('phoneScreen.enableWifiCalling')"
              @update:model-value="toggleWifiCalling"
            />
          </div>
          <p v-if="lebaraIdentityBusy(selected)" class="phone-mode-hint">
            {{ selected?.lebara_identity_message || t('phoneScreen.ukIdentityRecovering') }}
          </p>
          <p v-else-if="selected?.lebara_identity_status === 'failed'" class="phone-mode-hint is-warn">
            {{ selected.lebara_identity_message || t('phoneScreen.ukIdentityFailed') }}
            <button type="button" class="phone-lebara-retry" :disabled="modePending" @click="retryLebaraIdentity">{{ t('phoneScreen.retry') }}</button>
          </p>
          <p v-else-if="selected?.rf_lock" class="phone-mode-hint is-warn">
            {{ t('phoneScreen.rfLockWarning') }}
          </p>
        </section>
      </section>

      <div class="phone-side">
        <PhoneContactsPanel :device-id="selectedDevice" @dial="callee = $event" />
        <PhoneCallHistory :records="phone.history" />
      </div>
    </div>
  </div>
</template>

<style scoped src="../styles/phone.css"></style>
