<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { CalendarClockIcon, CardSimIcon, RotateCwIcon, SaveIcon, SlidersHorizontalIcon, XIcon } from '@lucide/vue'
import { devicesService } from '../services/devices'
import type { DeviceMgmtListItem } from '../types/api'
import type { AutomaticTask, AutomaticTaskInput, AutomaticTaskType } from '../types/automation'
import {
  automaticTaskProfileKey,
  automaticTaskProfileOption,
  automaticTaskToInput,
  currentAutomaticTaskICCID,
  defaultAutomaticTaskInput,
  flattenAutomaticTaskProfiles,
  mergeAutomaticTaskProfiles,
  validateAutomaticTaskInput
} from '../utils/automaticTaskEditor'
import type { AutomaticTaskProfileOption } from '../utils/automaticTaskEditor'
import { t } from '../i18n'
import { Button } from './ui/button'
import { ComboboxSelect } from './ui/combobox'
import type { ComboboxOption, ComboboxValue } from './ui/combobox'
import { DatePicker } from './ui/date-picker'
import { Field, FieldLabel } from './ui/field'
import { Input } from './ui/input'
import { Label } from './ui/label'
import { message } from './ui/message'
import { NumberField } from './ui/number-field'
import { Sheet, SheetContent, SheetFooter, SheetTitle } from './ui/sheet'
import { Switch } from './ui/switch'
import { TimePicker } from './ui/time-picker'
import { ToggleGroup, ToggleGroupItem } from './ui/toggle-group'
import { Tooltip, TooltipContent, TooltipTrigger } from './ui/tooltip'

const props = defineProps<{
  modelValue: boolean
  task: AutomaticTask | null
  devices: DeviceMgmtListItem[]
  saving: boolean
}>()

const emit = defineEmits<{
  'update:modelValue': [value: boolean]
  submit: [value: AutomaticTaskInput]
}>()

const profileOptions = ref<AutomaticTaskProfileOption[]>([])
const profilesLoading = ref(false)
const deviceBackend = ref('')
const configLoading = ref(false)
const configError = ref('')
const formError = ref('')
const nameInput = ref<{ focus: () => void } | null>(null)
let profileRequest = 0
let configRequest = 0

const form = reactive<AutomaticTaskInput>(defaultAutomaticTaskInput())
const selectedProfile = ref('')
const isPCSC = computed(() => deviceBackend.value === 'pcsc')
const deviceConfigUnavailable = computed(() => Boolean(form.device_id)
  && (configLoading.value || Boolean(configError.value)))
const taskControlsDisabled = computed(() => props.saving || deviceConfigUnavailable.value)

watch(() => props.modelValue, (open) => {
  if (!open) {
    configRequest++
    configLoading.value = false
    configError.value = ''
    deviceBackend.value = ''
    return
  }
  formError.value = ''
  Object.assign(form, props.task ? automaticTaskToInput(props.task) : defaultAutomaticTaskInput())
  if (!form.device_id && props.devices.length) form.device_id = props.devices[0].id
  selectedProfile.value = automaticTaskProfileKey(form.profile_iccid, form.profile_aid || '')
  resetProfileOptions(form.device_id)
  void loadDeviceConfig(form.device_id)
  if (form.profile_aid) void loadESIMProfiles()
})

function changeDevice(deviceID: string) {
  formError.value = ''
  form.profile_iccid = ''
  form.profile_aid = ''
  selectedProfile.value = ''
  resetProfileOptions(deviceID)
  void loadDeviceConfig(deviceID)
}

watch(() => form.task_type, (taskType) => {
  if (taskType === 'call' && !form.payload.hold_seconds) form.payload.hold_seconds = 10
  if (taskType === 'public_ip') form.environment = 'cellular'
})

watch(isPCSC, (pcsc) => {
  if (!pcsc) return
  form.environment = 'vowifi'
  if (form.task_type === 'public_ip') form.task_type = 'sms'
})

async function loadDeviceConfig(deviceID: string) {
  const requestID = ++configRequest
  deviceBackend.value = ''
  configError.value = ''
  configLoading.value = Boolean(deviceID)
  if (!deviceID) return
  const config = await devicesService.getConfig(deviceID)
  if (requestID !== configRequest) return
  configLoading.value = false
  if (!config.ok) {
    configError.value = config.error.message || t('automation.editor.configLoadFailed')
    return
  }
  const backend = config.data?.device_backend
  if (!backend) {
    configError.value = t('automation.editor.configNoBackend')
    return
  }
  deviceBackend.value = backend
}

async function loadESIMProfiles() {
  const deviceID = form.device_id
  if (!deviceID) return
  const requestID = ++profileRequest
  profilesLoading.value = true
  const overview = await devicesService.getEsimOverview(deviceID)
  if (requestID !== profileRequest) return
  profilesLoading.value = false
  if (!overview.ok) {
    message.error(overview.error.message || t('automation.editor.esimLoadFailed'))
    return
  }
  profileOptions.value = mergeAutomaticTaskProfiles(profileOptions.value, flattenAutomaticTaskProfiles(overview.data.profiles))
  const current = automaticTaskProfileKey(form.profile_iccid, form.profile_aid || '')
  if (current && profileOptions.value.some((item) => item.key === current)) selectedProfile.value = current
}

function resetProfileOptions(deviceID: string) {
  profileRequest++
  profilesLoading.value = false
  const current = props.devices.find((device) => device.id === deviceID)
  const iccid = currentAutomaticTaskICCID(current)
  const options: AutomaticTaskProfileOption[] = []
  if (iccid) options.push(automaticTaskProfileOption(iccid, '', t('automation.editor.currentSim')))
  if (form.profile_iccid) options.push(automaticTaskProfileOption(
    form.profile_iccid,
    form.profile_aid || '',
    form.profile_aid ? t('automation.editor.taskEsim') : t('automation.editor.taskSim')
  ))
  profileOptions.value = mergeAutomaticTaskProfiles([], options)
  if (!form.profile_iccid && iccid) {
    form.profile_iccid = iccid
    form.profile_aid = ''
  }
  selectedProfile.value = automaticTaskProfileKey(form.profile_iccid, form.profile_aid || '')
}

function applyProfile(key: string) {
  const option = profileOptions.value.find((item) => item.key === key)
  form.profile_iccid = option?.iccid || ''
  form.profile_aid = option?.aid || ''
}

const deviceOptions = computed<ComboboxOption[]>(() => props.devices.map((device) => ({ label: device.name || device.id, value: device.id })))
const profileSelectOptions = computed<ComboboxOption[]>(() => profileOptions.value.map((profile) => ({ label: profile.label, value: profile.key })))
const timezoneOptions: ComboboxOption[] = [
  { label: 'Asia/Shanghai', value: 'Asia/Shanghai' },
  { label: 'Europe/London', value: 'Europe/London' },
  { label: 'UTC', value: 'UTC' }
]

function comboboxText(value: ComboboxValue | ComboboxValue[] | null | undefined): string {
  return typeof value === 'string' || typeof value === 'number' ? String(value) : ''
}

// Element Plus fired @change only for a different, non-empty pick; keep that so re-picking the
// current device does not reset the chosen profile.
function selectDevice(value: ComboboxValue | ComboboxValue[] | null | undefined) {
  const deviceID = comboboxText(value)
  if (!deviceID || deviceID === form.device_id) return
  form.device_id = deviceID
  changeDevice(deviceID)
}

function selectProfile(value: ComboboxValue | ComboboxValue[] | null | undefined) {
  const key = comboboxText(value)
  if (!key) return
  selectedProfile.value = key
  applyProfile(key)
}

function selectTimezone(value: ComboboxValue | ComboboxValue[] | null | undefined) {
  const timezone = comboboxText(value)
  if (timezone) form.timezone = timezone
}

function setEnvironment(value: unknown) {
  if (value === 'vowifi' || value === 'cellular') form.environment = value
}

function setTaskType(value: unknown) {
  const taskType = String(value) as AutomaticTaskType
  if (taskType === 'sms' || taskType === 'call' || taskType === 'public_ip') form.task_type = taskType
}

function submit() {
  if (props.saving) return
  if (deviceConfigUnavailable.value) {
    formError.value = configError.value || t('automation.editor.configLoading')
    return
  }
  const error = validateAutomaticTaskInput(form)
  if (error) {
    formError.value = error
    message.warning(error)
    return
  }
  formError.value = ''
  emit('submit', {
    ...form,
    name: form.name.trim(),
    device_id: form.device_id.trim(),
    profile_iccid: form.profile_iccid.trim(),
    profile_aid: form.profile_aid?.trim(),
    timezone: form.timezone.trim(),
    payload: { ...form.payload, phone: form.payload.phone?.trim() }
  })
}

function handleOpenChange(open: boolean) {
  if (!open && props.saving) return
  emit('update:modelValue', open)
}

function focusNameInput() {
  nameInput.value?.focus()
}
</script>

<template>
  <Sheet :open="modelValue" @update:open="handleOpenChange">
    <SheetContent
      side="right"
      class="automatic-task-editor w-[min(720px,100vw)] gap-0 sm:max-w-none"
      overlay-class="automatic-task-editor-scrim"
      :show-close-button="false"
      :close-on-click-outside="!saving"
      :close-on-escape="!saving"
      :aria-describedby="undefined"
      @opened="focusNameInput"
    >
      <header class="editor-header">
        <span class="editor-icon" aria-hidden="true"><CalendarClockIcon class="size-4" /></span>
        <div>
          <span>TASK EDITOR</span>
          <SheetTitle>{{ task ? t('automation.editor.editTitle') : t('automation.editor.createTitle') }}</SheetTitle>
        </div>
        <Button variant="ghost" size="icon" class="size-11 rounded-full" :disabled="saving" :aria-label="t('automation.editor.closeAria')" @click="handleOpenChange(false)">
          <XIcon aria-hidden="true" />
        </Button>
      </header>

      <form class="task-form" @submit.prevent="submit">
        <div v-if="formError" class="form-error" role="alert">{{ formError }}</div>

        <section class="form-section">
          <header><SlidersHorizontalIcon class="section-icon" aria-hidden="true" /><div><h3>{{ t('automation.editor.sectionTarget') }}</h3><span>{{ t('automation.editor.sectionTargetHint') }}</span></div></header>
          <div class="form-grid form-grid-identity">
            <Field class="task-field">
              <FieldLabel for="automatic-task-name">{{ t('automation.editor.name') }}</FieldLabel>
              <Input id="automatic-task-name" ref="nameInput" v-model="form.name" maxlength="80" :disabled="saving" />
            </Field>
            <Field class="task-field">
              <FieldLabel for="automatic-task-enabled">{{ t('automation.editor.status') }}</FieldLabel>
              <div class="switch-row">
                <Switch id="automatic-task-enabled" v-model="form.enabled" :disabled="saving" />
                <Label for="automatic-task-enabled" class="font-normal">{{ form.enabled ? t('automation.editor.enabled') : t('automation.editor.disabled') }}</Label>
              </div>
            </Field>
            <Field class="task-field">
              <FieldLabel for="automatic-task-device">{{ t('automation.editor.device') }}</FieldLabel>
              <ComboboxSelect id="automatic-task-device" :model-value="form.device_id" :options="deviceOptions" class="w-full" :disabled="saving" @update:model-value="selectDevice" />
            </Field>
            <Field class="task-field">
              <FieldLabel for="automatic-task-profile">{{ t('automation.editor.profile') }}</FieldLabel>
              <div class="profile-selector">
                <ComboboxSelect id="automatic-task-profile" :model-value="selectedProfile" :options="profileSelectOptions" class="w-full" :loading="profilesLoading" :disabled="saving" @update:model-value="selectProfile" />
                <Tooltip>
                  <TooltipTrigger as-child>
                    <Button variant="outline" class="min-h-11" :loading="profilesLoading" :disabled="saving || !form.device_id" :aria-label="t('automation.editor.readProfiles')" @click="loadESIMProfiles">
                      <RotateCwIcon v-if="!profilesLoading" aria-hidden="true" /><span>{{ t('automation.editor.read') }}</span>
                    </Button>
                  </TooltipTrigger>
                  <TooltipContent>{{ t('automation.editor.readProfiles') }}</TooltipContent>
                </Tooltip>
              </div>
            </Field>
          </div>
        </section>

        <section class="form-section">
          <header><CardSimIcon class="section-icon" aria-hidden="true" /><div><h3>{{ t('automation.editor.sectionContent') }}</h3><span>{{ t('automation.editor.sectionContentHint') }}</span></div></header>
          <div v-if="configError" class="config-state config-error" role="alert">
            <span>{{ configError }}</span>
            <Button variant="ghost" class="shrink-0" :disabled="configLoading || saving" @click="loadDeviceConfig(form.device_id)">{{ t('automation.editor.reload') }}</Button>
          </div>
          <div v-else-if="configLoading" class="config-state" role="status">{{ t('automation.editor.capabilityLoading') }}</div>
          <Field class="task-field">
            <FieldLabel id="automatic-task-type-label">{{ t('automation.editor.taskType') }}</FieldLabel>
            <ToggleGroup type="single" required variant="outline" aria-labelledby="automatic-task-type-label" :model-value="form.task_type" :disabled="taskControlsDisabled" @update:model-value="setTaskType">
              <ToggleGroupItem value="sms">{{ t('automation.type.sms') }}</ToggleGroupItem>
              <ToggleGroupItem value="call">{{ t('automation.type.call') }}</ToggleGroupItem>
              <ToggleGroupItem value="public_ip" :disabled="isPCSC">{{ t('automation.type.publicIp') }}</ToggleGroupItem>
            </ToggleGroup>
          </Field>

          <Field v-if="form.task_type !== 'public_ip'" class="task-field">
            <FieldLabel id="automatic-task-environment-label">{{ t('automation.editor.environment') }}</FieldLabel>
            <ToggleGroup type="single" required variant="outline" aria-labelledby="automatic-task-environment-label" :model-value="form.environment" :disabled="taskControlsDisabled" @update:model-value="setEnvironment">
              <ToggleGroupItem value="vowifi">VoWiFi</ToggleGroupItem>
              <ToggleGroupItem value="cellular" :disabled="isPCSC">{{ t('automation.environment.cellular') }}</ToggleGroupItem>
            </ToggleGroup>
          </Field>

          <div v-if="form.task_type === 'sms'" class="form-grid">
            <Field class="task-field"><FieldLabel for="automatic-task-sms-phone">{{ t('automation.editor.recipient') }}</FieldLabel><Input id="automatic-task-sms-phone" v-model="form.payload.phone" maxlength="32" :disabled="taskControlsDisabled" /></Field>
            <Field class="task-field"><FieldLabel for="automatic-task-sms-message">{{ t('automation.editor.smsContent') }}</FieldLabel><Input id="automatic-task-sms-message" v-model="form.payload.message" maxlength="1000" :disabled="taskControlsDisabled" /></Field>
          </div>
          <div v-if="form.task_type === 'call'" class="form-grid">
            <Field class="task-field"><FieldLabel for="automatic-task-call-phone">{{ t('automation.editor.callNumber') }}</FieldLabel><Input id="automatic-task-call-phone" v-model="form.payload.phone" maxlength="32" :disabled="taskControlsDisabled" /></Field>
            <Field class="task-field"><FieldLabel for="automatic-task-hold-seconds">{{ t('automation.editor.holdSeconds') }}</FieldLabel><NumberField id="automatic-task-hold-seconds" v-model="form.payload.hold_seconds" :min="1" :max="60" :disabled="taskControlsDisabled" class="w-full" /></Field>
          </div>
        </section>

        <section class="form-section">
          <header><CalendarClockIcon class="section-icon" aria-hidden="true" /><div><h3>{{ t('automation.editor.sectionSchedule') }}</h3><span>{{ t('automation.editor.sectionScheduleHint') }}</span></div></header>
          <div class="form-grid form-grid-schedule">
            <Field class="task-field"><FieldLabel for="automatic-task-start-date">{{ t('automation.editor.startDate') }}</FieldLabel><DatePicker id="automatic-task-start-date" v-model="form.start_date" :disabled="saving" class="w-full" /></Field>
            <Field class="task-field"><FieldLabel for="automatic-task-run-time">{{ t('automation.editor.runTime') }}</FieldLabel><TimePicker id="automatic-task-run-time" v-model="form.run_time" :minute-step="1" :disabled="saving" class="w-full" /></Field>
            <Field class="task-field"><FieldLabel for="automatic-task-interval-days">{{ t('automation.editor.intervalDays') }}</FieldLabel><NumberField id="automatic-task-interval-days" :model-value="form.interval_days" :min="1" :max="365" :disabled="saving" class="w-full" @update:model-value="form.interval_days = $event ?? 1" /></Field>
            <Field class="task-field">
              <FieldLabel for="automatic-task-timezone">{{ t('automation.editor.timezone') }}</FieldLabel>
              <ComboboxSelect id="automatic-task-timezone" :model-value="form.timezone" :options="timezoneOptions" allow-create :disabled="saving" class="w-full" @update:model-value="selectTimezone" />
            </Field>
            <Field class="task-field"><FieldLabel for="automatic-task-retry">{{ t('automation.editor.retry') }}</FieldLabel><NumberField id="automatic-task-retry" :model-value="form.retry_count" :min="0" :max="10" :disabled="saving" class="w-full" @update:model-value="form.retry_count = $event ?? 0" /></Field>
            <Field class="task-field">
              <FieldLabel for="automatic-task-notify">{{ t('automation.editor.notify') }}</FieldLabel>
              <div class="switch-row">
                <Switch id="automatic-task-notify" v-model="form.notify" :disabled="saving" />
                <Label for="automatic-task-notify" class="font-normal">{{ form.notify ? t('automation.editor.notifyOn') : t('automation.editor.notifyOff') }}</Label>
              </div>
            </Field>
          </div>
        </section>
      </form>

      <SheetFooter class="editor-footer">
        <span>{{ task ? t('automation.editor.footerEdit') : t('automation.editor.footerCreate') }}</span>
        <div>
          <Button variant="outline" :disabled="saving" @click="handleOpenChange(false)">{{ t('common.cancel') }}</Button>
          <Button :loading="saving" :disabled="saving || deviceConfigUnavailable" @click="submit"><SaveIcon v-if="!saving" aria-hidden="true" />{{ t('automation.editor.save') }}</Button>
        </div>
      </SheetFooter>
    </SheetContent>
  </Sheet>
</template>

<style scoped>
:global(.automatic-task-editor-scrim) { background: color-mix(in srgb, #000 54%, transparent); }
:global(.automatic-task-editor) { border-radius: var(--ui-radius-lg) 0 0 var(--ui-radius-lg); background: var(--ui-surface); overflow: hidden; }
.editor-header { width: 100%; min-width: 0; min-height: 70px; flex: 0 0 auto; padding: 12px 18px; border-bottom: 1px solid var(--ui-border); color: var(--ui-text); display: grid; grid-template-columns: auto minmax(0, 1fr) auto; align-items: center; gap: 10px; }
.editor-icon { width: 38px; height: 38px; border: 1px solid color-mix(in srgb, var(--ui-primary) 42%, var(--ui-border)); border-radius: var(--ui-radius-md); background: color-mix(in srgb, var(--ui-primary) 9%, transparent); color: var(--ui-primary); display: grid; place-items: center; }
.editor-header div > span { color: var(--ui-primary); font: var(--ui-font-caption)/1.2 ui-monospace, SFMono-Regular, Menlo, monospace; letter-spacing: .14em; }
.editor-header h2 { margin: 4px 0 0; color: var(--ui-text); font-size: 18px; }
.form-error { margin-bottom: 14px; padding: 10px 12px; border: 1px solid color-mix(in srgb, var(--ui-danger) 40%, var(--ui-border)); border-radius: var(--ui-radius-md); background: color-mix(in srgb, var(--ui-danger) 7%, transparent); color: var(--ui-danger); font-size: var(--ui-font-body-sm); }
.config-state { min-height: 44px; margin-bottom: 14px; padding: 8px 10px; border: 1px solid var(--ui-border); border-radius: var(--ui-radius-md); background: color-mix(in srgb, var(--ui-primary) 5%, transparent); color: var(--ui-text-muted); display: flex; align-items: center; justify-content: space-between; gap: 10px; font-size: var(--ui-font-body-sm); }
.config-error { border-color: color-mix(in srgb, var(--ui-danger) 40%, var(--ui-border)); background: color-mix(in srgb, var(--ui-danger) 7%, transparent); color: var(--ui-danger); }
.form-section { padding: 14px 0 2px; border-bottom: 1px solid var(--ui-border); }
.form-section:last-child { border-bottom: 0; }
.form-section > header { margin-bottom: 14px; display: flex; align-items: flex-start; gap: 9px; }
.form-section > header > .section-icon { width: 18px; height: 18px; flex: 0 0 auto; margin-top: 2px; color: var(--ui-primary); }
.form-section h3, .form-section header span { display: block; }
.form-section h3 { margin: 0; color: var(--ui-text); font-size: 15px; }
.form-section header span { margin-top: 3px; color: var(--ui-muted); font-size: var(--ui-font-body-sm); }
.task-form { min-height: 0; flex: 1 1 auto; padding: 16px 18px 0; overflow-y: auto; }
.task-field { margin-bottom: 15px; gap: 8px; }
.task-form :deep(:is([data-slot="input"], [data-slot="button"], [data-slot="toggle-group-item"], [data-slot="number-field-content"], [data-slot="combobox-anchor"], [data-slot="date-picker"], [data-slot="time-picker"])) { min-height: 44px; }
.switch-row { min-height: 44px; display: flex; align-items: center; gap: 10px; }
.profile-selector { width: 100%; display: grid; grid-template-columns: minmax(0, 1fr) auto; gap: 8px; }
.form-grid { display: grid; grid-template-columns: minmax(0, 2fr) minmax(160px, 1fr); gap: 0 16px; }
.form-grid-identity { grid-template-columns: minmax(0, 1fr) minmax(160px, .5fr); }
.form-grid-schedule { grid-template-columns: repeat(3, minmax(0, 1fr)); }
.editor-footer { min-height: 70px; flex: 0 0 auto; margin: 0; padding: 0 18px; border-top: 1px solid var(--ui-border); display: flex; flex-direction: row; align-items: center; justify-content: space-between; gap: 12px; }
.editor-footer > span { color: var(--ui-muted); font-size: var(--ui-font-body-sm); }
.editor-footer > div { display: flex; gap: 8px; }
.editor-footer :deep([data-slot="button"]) { min-height: 44px; }
@media (max-width: 640px) {
  :global(.automatic-task-editor) { border-radius: 0; }
  .task-form { padding-inline: 14px; }
  .form-grid, .form-grid-schedule { grid-template-columns: minmax(0, 1fr); }
  .switch-row { min-width: 44px; min-height: 44px; }
  .task-form :deep([data-slot="number-field-decrement"]),
  .task-form :deep([data-slot="number-field-increment"]) { width: 44px; height: 44px; }
  .editor-footer { padding: 10px 14px calc(10px + env(safe-area-inset-bottom)); align-items: stretch; flex-direction: column; }
  .editor-footer > div { display: grid; grid-template-columns: 1fr 1fr; }
}
@media (prefers-reduced-motion: reduce) {
  :global(.automatic-task-editor), :global(.automatic-task-editor-scrim) { animation: none !important; transition-duration: 120ms !important; }
}
</style>
