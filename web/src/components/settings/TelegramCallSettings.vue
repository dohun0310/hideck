<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { currentIntlLocale, t } from '../../i18n'
import { Badge } from '../ui/badge'
import { Button } from '../ui/button'
import { Checkbox } from '../ui/checkbox'
import { Input } from '../ui/input'
import { PasswordInput } from '../ui/input-group'
import { Label } from '../ui/label'
import { message } from '../ui/message'
import { MessageBox } from '../ui/message-box'
import { NumberField } from '../ui/number-field'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '../ui/select'
import { Switch } from '../ui/switch'
import { SaveIcon } from '@lucide/vue'
import { devicesService } from '../../services/devices'
import {
  telegramCallService,
  type SimulatedCall,
  type TelegramCallAccount,
  type TelegramCallSettings,
  type TelegramCallSettingsPayload,
  type TelegramCallStatus,
} from '../../services/telegram-call'
import {
  accountStateLabel,
  codeDeliveryHint,
  forwardResultFailed,
  forwardResultLabel,
  forwardStateLabel,
  simulatedCallHeardAudio,
  simulatedCallStateLabel,
  simulatedCallTitle,
  userLabel,
  validTelegramTarget,
} from '../../utils/telegramCallPresentation'

const STATUS_POLL_MS = 3000
const SIMULATED_DEVICE = 'sim'
const MIN_MEDIA_PORT = 1024

const emptyAccount = (): TelegramCallAccount => ({ state: 'unconfigured', target: { input: '', resolved: false } })

const form = reactive<TelegramCallSettingsPayload>({
  enabled: false,
  api_id: 0,
  api_hash: '',
  clear_api_hash: false,
  target: '',
  proxy: '',
  devices: [],
  ring_seconds: 45,
  media_port: 0,
  dial_enabled: false,
  dial_device: '',
  simulation_enabled: false,
})
const status = ref<TelegramCallStatus>({ account: emptyAccount() })
const apiHashSet = ref(false)
// Simulated calls can be started once the switch is saved.
const simulationSaved = ref(false)
const devices = ref<Array<{ id: string; name: string }>>([])
const simulatedCalls = ref<SimulatedCall[]>([])
const loading = ref(true)
const loadError = ref('')
const saving = ref(false)
const loginBusy = ref(false)
const simulating = ref(false)
const savedSnapshot = ref('')
const loginPhone = ref('')
const loginCode = ref('')
const loginPassword = ref('')
const simulatedDevice = ref(SIMULATED_DEVICE)
const simulatedCaller = ref('')
let pollTimer: number | undefined

// An unset api_id is an empty field, not a zero the user has to delete.
const apiIdText = computed({
  get: () => (form.api_id > 0 ? String(form.api_id) : ''),
  set: (value: string) => {
    const digits = value.replace(/[^0-9]/g, '').slice(0, 12)
    form.api_id = digits ? Number(digits) : 0
  },
})
const account = computed(() => status.value.account)
const accountLabel = computed(() => accountStateLabel(account.value))
const hasUnsavedChanges = computed(() => savedSnapshot.value !== JSON.stringify(form))
const credentialsReady = computed(() => form.api_id > 0 && (apiHashSet.value || form.api_hash.trim() !== ''))
const waitingForCode = computed(() => account.value.state === 'wait_code' || account.value.state === 'wait_email_code')
const liveSimulatedCalls = computed(() => simulatedCalls.value.filter(call => call.state !== 'ended'))
const recentSimulatedCalls = computed(() => simulatedCalls.value.filter(call => call.state === 'ended').slice(0, 3))
const accountBadges = { ok: 'success', pending: 'accent', warn: 'destructive', idle: 'outline' } as const
const deviceName = (id: string) => {
  if (id === SIMULATED_DEVICE) return t('telegramCall.simDevice')
  return devices.value.find(device => device.id === id)?.name || id
}

function toggleDevice(id: string, selected: boolean) {
  form.devices = selected ? [...form.devices, id] : form.devices.filter(item => item !== id)
}

function applySettings(settings: TelegramCallSettings) {
  Object.assign(form, {
    enabled: settings.enabled,
    api_id: settings.api_id,
    api_hash: '',
    clear_api_hash: false,
    target: settings.target,
    proxy: settings.proxy,
    devices: [...(settings.devices || [])],
    ring_seconds: settings.ring_seconds,
    media_port: settings.media_port,
    dial_enabled: settings.dial_enabled,
    dial_device: settings.dial_device || '',
    simulation_enabled: settings.simulation_enabled,
  })
  apiHashSet.value = settings.api_hash_set
  simulationSaved.value = settings.simulation_enabled
  if (!settings.simulation_enabled) simulatedCalls.value = []
  status.value = settings.status
  savedSnapshot.value = JSON.stringify(form)
}

async function load() {
  loading.value = true
  loadError.value = ''
  const [settingsResult, devicesResult] = await Promise.all([
    telegramCallService.getSettings(),
    devicesService.listManaged(),
  ])
  loading.value = false
  if (!settingsResult.ok) {
    loadError.value = settingsResult.error.message || t('telegramCall.loadFailed')
    return
  }
  applySettings(settingsResult.data)
  if (devicesResult.ok) {
    devices.value = devicesResult.data.devices.map(device => ({ id: device.id, name: device.name || device.id }))
  }
  await refreshSimulatedCalls()
}

async function refreshStatus() {
  if (loading.value || loadError.value || document.hidden) return
  const result = await telegramCallService.getStatus()
  if (result.ok) status.value = result.data
  await refreshSimulatedCalls()
}

async function refreshSimulatedCalls() {
  if (!simulationSaved.value) return
  const result = await telegramCallService.listSimulatedCalls()
  if (result.ok) simulatedCalls.value = result.data
}

// The simulated dial device goes away with the simulation switch.
watch(() => form.simulation_enabled, enabled => {
  if (!enabled && form.dial_device === SIMULATED_DEVICE) form.dial_device = ''
})

async function save() {
  const inUse = form.enabled || form.dial_enabled
  if (inUse && !validTelegramTarget(form.target)) {
    message.warning(t('telegramCall.targetRequired'))
    return
  }
  if (inUse && !credentialsReady.value) {
    message.warning(t('telegramCall.credentials'))
    return
  }
  if (form.dial_enabled && !form.dial_device) {
    message.warning(t('telegramCall.deviceRequired'))
    return
  }
  if (form.media_port !== 0 && form.media_port < MIN_MEDIA_PORT) {
    message.warning(t('telegramCall.portRange', { min: MIN_MEDIA_PORT }))
    return
  }
  saving.value = true
  const result = await telegramCallService.saveSettings({ ...form, devices: [...form.devices] })
  saving.value = false
  if (!result.ok) {
    message.error(result.error.message || t('telegramCall.saveFailed'))
    return
  }
  applySettings(result.data)
  message.success(t('telegramCall.saved'))
}

async function runLogin(step: () => ReturnType<typeof telegramCallService.loginStart>, done?: string) {
  loginBusy.value = true
  const result = await step()
  loginBusy.value = false
  if (!result.ok) {
    message.error(result.error.message || t('telegramCall.signInFailed'))
    await refreshStatus()
    return false
  }
  status.value = { ...status.value, account: result.data.account }
  if (result.data.warning) message.warning(result.data.warning)
  else if (done && result.data.account.state === 'ready') message.success(done)
  return true
}

async function requestCode() {
  if (await runLogin(() => telegramCallService.loginStart(loginPhone.value.trim()))) loginCode.value = ''
}

async function submitCode() {
  if (await runLogin(() => telegramCallService.loginCode(loginCode.value.trim()), t('telegramCall.signedIn'))) loginCode.value = ''
}

async function submitPassword() {
  if (await runLogin(() => telegramCallService.loginPassword(loginPassword.value), t('telegramCall.signedIn'))) loginPassword.value = ''
}

async function cancelLogin() {
  await runLogin(() => telegramCallService.loginCancel())
  loginCode.value = ''
  loginPassword.value = ''
}

async function logout() {
  try {
    await MessageBox.confirm(
      t('telegramCall.logoutHint'),
      t('telegramCall.logoutTitle'),
      { type: 'warning', confirmButtonText: t('telegramCall.signOut'), cancelButtonText: t('common.cancel') },
    )
  } catch {
    return
  }
  if (await runLogin(() => telegramCallService.logout())) message.success(t('telegramCall.signedOut'))
}

async function startSimulatedCall() {
  simulating.value = true
  const result = await telegramCallService.startSimulatedCall({
    device_id: simulatedDevice.value === SIMULATED_DEVICE ? '' : simulatedDevice.value,
    caller: simulatedCaller.value.trim(),
  })
  simulating.value = false
  if (!result.ok) {
    message.error(result.error.message || t('telegramCall.simStartFailed'))
    return
  }
  message.success(form.enabled && !hasUnsavedChanges.value
    ? t('telegramCall.simForward')
    : t('telegramCall.simWeb'))
  await refreshSimulatedCalls()
}

async function endSimulatedCall(call: SimulatedCall) {
  const result = await telegramCallService.endSimulatedCall(call.call_id)
  if (!result.ok) message.error(result.error.message || t('telegramCall.simStopFailed'))
  await refreshSimulatedCalls()
}

function formatTime(value?: string) {
  if (!value) return ''
  return new Intl.DateTimeFormat(currentIntlLocale(), { dateStyle: 'short', timeStyle: 'medium' }).format(new Date(value))
}

onMounted(async () => {
  await load()
  pollTimer = window.setInterval(refreshStatus, STATUS_POLL_MS)
})

onBeforeUnmount(() => {
  if (pollTimer !== undefined) window.clearInterval(pollTimer)
})
</script>

<template>
  <section class="tgcall" aria-labelledby="telegram-call-title">
    <div class="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
      <div class="min-w-0">
        <h2 id="telegram-call-title" class="tgcall-title">{{ t('telegramCall.title') }}</h2>
        <p class="text-xs text-[var(--ui-muted)]">{{ t('telegramCall.summary') }}</p>
      </div>
      <div class="flex shrink-0 items-center gap-2">
        <Switch id="telegram-call-enabled" v-model="form.enabled" :disabled="loading || saving || !!loadError" />
        <Label for="telegram-call-enabled" class="font-normal">{{ t('telegramCall.forward') }}</Label>
      </div>
    </div>

    <div v-if="loading" class="mt-6 text-sm text-[var(--ui-muted)]" role="status">{{ t('telegramCall.loading') }}</div>
    <div v-else-if="loadError" class="tgcall-load-error mt-6" role="alert">
      <span>{{ loadError }}</span>
      <Button variant="outline" @click="load">{{ t('telegramCall.reload') }}</Button>
    </div>
    <div v-else class="mt-6 grid min-w-0 gap-6 xl:grid-cols-[minmax(0,1.4fr)_minmax(280px,0.6fr)]">
      <div class="grid min-w-0 content-start gap-4 sm:grid-cols-2">
        <p class="tgcall-hint sm:col-span-2">{{ t('telegramCall.accountHint') }}</p>
        <label class="tgcall-field">
          <span>api_id</span>
          <Input v-model="apiIdText" class="h-10" inputmode="numeric" autocomplete="off" :placeholder="t('telegramCall.idExample')" />
        </label>
        <div class="tgcall-field">
          <label for="telegram-call-api-hash">api_hash</label>
          <PasswordInput
            id="telegram-call-api-hash"
            v-model="form.api_hash"
            class="h-10"
            autocomplete="off"
            :disabled="form.clear_api_hash"
            :placeholder="apiHashSet ? t('telegramCall.keepHash') : t('telegramCall.hashFormat')"
          />
          <div v-if="apiHashSet" class="tgcall-check">
            <Checkbox id="telegram-call-clear-hash" v-model="form.clear_api_hash" />
            <Label for="telegram-call-clear-hash">{{ t('telegramCall.clearHash') }}</Label>
          </div>
        </div>
        <label class="tgcall-field sm:col-span-2">
          <span>{{ t('telegramCall.recipient') }}</span>
          <Input v-model="form.target" class="h-10" :placeholder="t('telegramCall.recipientExample')" />
          <small v-if="account.target.resolved" class="tgcall-ok">{{ t('telegramCall.found', { user: userLabel(account.target.user) }) }}</small>
          <small v-else-if="account.target.error" class="tgcall-warn">{{ account.target.error }}</small>
          <small v-else>{{ t('telegramCall.who') }}</small>
        </label>
        <fieldset class="tgcall-group sm:col-span-2">
          <legend>{{ t('telegramCall.devices') }}</legend>
          <div v-for="device in devices" :key="device.id" class="tgcall-check">
            <Checkbox
              :id="`telegram-call-device-${device.id}`"
              :model-value="form.devices.includes(device.id)"
              @update:model-value="(value: unknown) => toggleDevice(device.id, value === true)"
            />
            <Label :for="`telegram-call-device-${device.id}`">{{ device.name }}</Label>
          </div>
          <p class="tgcall-hint">{{ t('telegramCall.filterHint') }} <template v-if="form.simulation_enabled">{{ t('telegramCall.filterSim') }}</template></p>
        </fieldset>
        <div class="tgcall-field">
          <label for="telegram-call-ring">{{ t('telegramCall.duration') }}</label>
          <NumberField id="telegram-call-ring" v-model="form.ring_seconds" :min="10" :max="90" size="lg" />
          <small>{{ t('telegramCall.durationHint') }}</small>
        </div>
        <div class="tgcall-field">
          <label for="telegram-call-port">{{ t('telegramCall.port') }}</label>
          <NumberField id="telegram-call-port" v-model="form.media_port" :min="0" :max="65535" size="lg" />
          <small>{{ t('telegramCall.portHint') }}</small>
        </div>
        <label class="tgcall-field sm:col-span-2">
          <span>{{ t('telegramCall.proxy') }}</span>
          <Input v-model="form.proxy" class="h-10" placeholder="socks5://127.0.0.1:1080" autocomplete="off" />
          <small>{{ t('telegramCall.proxyHint') }}</small>
        </label>
        <div class="tgcall-option sm:col-span-2">
          <div class="flex items-center justify-between gap-3">
            <Label for="telegram-call-dial">{{ t('telegramCall.dial') }}</Label>
            <Switch id="telegram-call-dial" v-model="form.dial_enabled" :disabled="saving" />
          </div>
          <p class="tgcall-hint">{{ t('telegramCall.dialHint') }}</p>
          <div v-if="form.dial_enabled" class="tgcall-field">
            <label for="telegram-call-dial-device">{{ t('telegramCall.dialDevice') }}</label>
            <Select v-model="form.dial_device">
              <SelectTrigger id="telegram-call-dial-device" class="h-10! w-full"><SelectValue :placeholder="t('telegramCall.select')" /></SelectTrigger>
              <SelectContent>
                <SelectItem v-if="form.simulation_enabled" :value="SIMULATED_DEVICE">{{ t('telegramCall.simOption') }}</SelectItem>
                <SelectItem v-for="device in devices" :key="device.id" :value="device.id">{{ device.name }}</SelectItem>
              </SelectContent>
            </Select>
            <small v-if="form.simulation_enabled">{{ t('telegramCall.simDialHint') }}</small>
          </div>
        </div>
        <div class="tgcall-option sm:col-span-2">
          <div class="flex items-center justify-between gap-3">
            <Label for="telegram-call-simulation">{{ t('telegramCall.simulation') }}</Label>
            <Switch id="telegram-call-simulation" v-model="form.simulation_enabled" :disabled="saving" />
          </div>
          <p class="tgcall-hint">{{ t('telegramCall.simHint') }}</p>
        </div>
        <div class="tgcall-actions sm:col-span-2">
          <Button size="lg" :loading="saving" :disabled="saving || !hasUnsavedChanges" @click="save">
            <SaveIcon v-if="!saving" class="size-4" aria-hidden="true" />
            {{ t('telegramCall.save') }}
          </Button>
          <p v-if="hasUnsavedChanges" class="text-xs text-[var(--ui-muted)]">{{ t('telegramCall.unsaved') }}</p>
        </div>
      </div>

      <aside class="tgcall-side">
        <div class="tgcall-panel" aria-live="polite">
          <div class="flex items-center justify-between gap-3">
            <strong>{{ t('telegramCall.account') }}</strong>
            <Badge :variant="accountBadges[accountLabel.tone]">{{ accountLabel.text }}</Badge>
          </div>
          <p v-if="account.error" class="tgcall-warn break-words">{{ account.error }}</p>

          <p v-if="account.state === 'unconfigured'" class="tgcall-hint">{{ t('telegramCall.setup') }}</p>
          <p v-else-if="account.state === 'connecting'" class="tgcall-hint">{{ t('telegramCall.server') }}</p>
          <p v-else-if="account.state === 'error'" class="tgcall-hint">{{ t('telegramCall.retry') }}</p>

          <form v-else-if="account.state === 'logged_out'" class="tgcall-login" @submit.prevent="requestCode">
            <label for="telegram-call-phone">{{ t('telegramCall.phone') }}</label>
            <Input id="telegram-call-phone" v-model="loginPhone" class="h-10" type="tel" placeholder="+82" autocomplete="off" />
            <Button type="submit" :loading="loginBusy" :disabled="loginBusy || !loginPhone.trim()">{{ t('telegramCall.getCode') }}</Button>
          </form>

          <form v-else-if="waitingForCode" class="tgcall-login" @submit.prevent="submitCode">
            <p class="tgcall-hint">{{ account.login_phone }} · {{ codeDeliveryHint(account) }}</p>
            <label for="telegram-call-code">{{ t('telegramCall.code') }}</label>
            <Input
              id="telegram-call-code"
              v-model="loginCode"
              class="h-10"
              inputmode="numeric"
              autocomplete="one-time-code"
              :maxlength="account.code_length || 12"
            />
            <div class="tgcall-login-actions">
              <Button type="submit" :loading="loginBusy" :disabled="loginBusy || !loginCode.trim()">{{ t('telegramCall.signIn') }}</Button>
              <Button type="button" variant="outline" :disabled="loginBusy" @click="cancelLogin">{{ t('common.cancel') }}</Button>
            </div>
          </form>

          <form v-else-if="account.state === 'wait_password'" class="tgcall-login" @submit.prevent="submitPassword">
            <p class="tgcall-hint">
              {{ t('telegramCall.twoStep') }} <template v-if="account.password_hint">{{ t('telegramCall.hint', { hint: account.password_hint }) }}</template>
            </p>
            <label for="telegram-call-password">{{ t('telegramCall.password') }}</label>
            <PasswordInput id="telegram-call-password" v-model="loginPassword" class="h-10" autocomplete="off" />
            <div class="tgcall-login-actions">
              <Button type="submit" :loading="loginBusy" :disabled="loginBusy || !loginPassword">{{ t('telegramCall.signIn') }}</Button>
              <Button type="button" variant="outline" :disabled="loginBusy" @click="cancelLogin">{{ t('common.cancel') }}</Button>
            </div>
          </form>

          <div v-else-if="account.state === 'ready'" class="tgcall-login">
            <p class="tgcall-hint">{{ t('telegramCall.current', { user: userLabel(account.self) }) }}</p>
            <Button variant="outline" :loading="loginBusy" :disabled="loginBusy" @click="logout">{{ t('telegramCall.signOut') }}</Button>
          </div>
        </div>

        <div class="tgcall-panel" aria-live="polite">
          <strong>{{ t('telegramCall.status') }}</strong>
          <p v-if="status.active">
            {{ t('telegramCall.active', { state: forwardStateLabel(status.active), peer: status.active.peer || t('telegramCall.unknown'), device: deviceName(status.active.device_id) }) }}
          </p>
          <p v-else class="tgcall-hint">{{ t('telegramCall.noCall') }}</p>
          <p v-if="status.last" class="text-xs" :class="forwardResultFailed(status.last) ? 'tgcall-warn' : 'text-[var(--ui-muted)]'">
            {{ status.last.direction === 'outbound' ? t('telegramCall.lastOutbound') : t('telegramCall.lastInbound') }} {{ formatTime(status.last.ended_at) }} · {{ status.last.peer || t('telegramCall.unknown') }} · {{ forwardResultLabel(status.last) }}
            <template v-if="status.last.detail"> ({{ status.last.detail }})</template>
          </p>
        </div>

        <div v-if="simulationSaved" class="tgcall-panel">
          <strong>{{ t('telegramCall.simTitle') }}</strong>
          <p class="tgcall-hint">{{ t('telegramCall.simHelp') }}</p>
          <Select v-model="simulatedDevice">
            <SelectTrigger class="h-10! w-full" :aria-label="t('telegramCall.simTarget')"><SelectValue /></SelectTrigger>
            <SelectContent>
              <SelectItem :value="SIMULATED_DEVICE">{{ t('telegramCall.simDevice') }}</SelectItem>
              <SelectItem v-for="device in devices" :key="device.id" :value="device.id">{{ device.name }}</SelectItem>
            </SelectContent>
          </Select>
          <Input v-model="simulatedCaller" class="h-10" :placeholder="t('telegramCall.caller')" :aria-label="t('telegramCall.callerLabel')" />
          <Button variant="outline" :loading="simulating" :disabled="simulating" @click="startSimulatedCall">{{ t('telegramCall.startSim') }}</Button>
          <ul v-if="liveSimulatedCalls.length || recentSimulatedCalls.length" class="tgcall-sim-list">
            <li v-for="call in [...liveSimulatedCalls, ...recentSimulatedCalls]" :key="call.call_id">
              <div class="min-w-0">
                <div class="font-semibold text-[var(--ui-text)]">{{ simulatedCallTitle(call, deviceName(call.device_id)) }}</div>
                <div class="text-xs text-[var(--ui-muted)]">
                  {{ simulatedCallStateLabel(call) }}
                  <template v-if="call.answered_at"> · {{ simulatedCallHeardAudio(call) ? t('telegramCall.heard') : t('telegramCall.notHeard') }}</template>
                  <template v-if="call.digits"> · {{ t('telegramCall.digits') }} <code>{{ call.digits }}</code></template>
                </div>
              </div>
              <Button v-if="call.state !== 'ended'" variant="outline" size="sm" @click="endSimulatedCall(call)">{{ t('telegramCall.hangup') }}</Button>
            </li>
          </ul>
        </div>
      </aside>
    </div>
  </section>
</template>

<style scoped>
.tgcall { min-width: 0; }
.tgcall-title { font-size: var(--ui-font-title); font-weight: var(--ui-font-weight-title); color: var(--ui-text); }
.tgcall-field { display: grid; min-width: 0; align-content: start; gap: 8px; color: var(--ui-text-muted); font-size: 12px; font-weight: 700; }
.tgcall-field small { font-weight: 400; line-height: 1.5; }
.tgcall-group { min-width: 0; padding: 14px 16px; border: 1px solid var(--ui-border); border-radius: var(--ui-radius-lg); }
.tgcall-group legend { padding: 0 6px; color: var(--ui-text-muted); font-size: 12px; font-weight: 700; }
.tgcall-check { display: flex; align-items: center; gap: 8px; min-height: 32px; }
.tgcall-check :deep([data-slot=label]) { color: var(--ui-text); font-size: 14px; font-weight: 400; }
.tgcall-option { display: grid; min-width: 0; gap: 10px; padding-top: 16px; border-top: 1px solid var(--ui-border); }
.tgcall-hint { color: var(--ui-text-muted); font-size: 12px; line-height: 1.6; }
.tgcall-ok { color: var(--ui-success); }
.tgcall-warn { color: var(--ui-danger); }
.tgcall-actions { display: flex; flex-wrap: wrap; align-items: center; gap: 10px; }
.tgcall-actions > [data-slot=button] { min-height: 44px; }
.tgcall-side { display: grid; align-content: start; gap: 16px; min-width: 0; }
.tgcall-panel { display: grid; min-width: 0; gap: 10px; padding: 12px 0; border-top: 1px solid var(--ui-border); font-size: 13px; }
.tgcall-login { display: grid; gap: 8px; }
.tgcall-login label { color: var(--ui-text-muted); font-size: 12px; font-weight: 700; }
.tgcall-login :deep([data-slot=button]), .tgcall-panel > [data-slot=button] { min-height: 44px; }
.tgcall-login-actions { display: flex; gap: 8px; }
.tgcall-sim-list { display: grid; padding: 0; list-style: none; }
.tgcall-sim-list li { display: flex; align-items: center; justify-content: space-between; gap: 12px; padding: 10px 0; border-top: 1px solid var(--ui-border); }
.tgcall-load-error { display: flex; align-items: center; justify-content: space-between; gap: 12px; padding: 16px; border: 1px dashed var(--ui-border); border-radius: var(--ui-radius-md); color: var(--ui-danger); }
@media (max-width: 640px) {
  .tgcall-actions > [data-slot=button], .tgcall-login-actions > [data-slot=button] { width: 100%; }
  .tgcall-login-actions, .tgcall-load-error { align-items: stretch; flex-direction: column; }
}
</style>
