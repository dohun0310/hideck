<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { Button } from '../ui/button'
import { InputGroup, InputGroupInput } from '../ui/input-group'
import { message } from '../ui/message'
import { MessageBox } from '../ui/message-box'
import { NumberField } from '../ui/number-field'
import { Switch } from '../ui/switch'
import { MinusIcon, PlusIcon, UploadIcon } from '@lucide/vue'
import { devicesService } from '../../services/devices'
import {
  systemService,
  type AutoAnswerDeviceSettings,
  type AutoAnswerSettings
} from '../../services/system'
import { t } from '../../i18n'

type DeviceRow = AutoAnswerDeviceSettings & { name: string }
type SavedDeviceSettings = Pick<AutoAnswerDeviceSettings, 'enabled' | 'delay_seconds'>
const DEFAULT_AUTO_ANSWER_DELAY_SECONDS = 8
const DEVICE_SEARCH_THRESHOLD = 5
const DEVICE_SAVE_BATCH_SIZE = 4

const settings = ref<AutoAnswerSettings>({ audio_ready: false, audio_name: '', devices: [] })
const rows = ref<DeviceRow[]>([])
const loading = ref(true)
const loaded = ref(false)
const loadError = ref('')
const savingDevices = ref(new Set<string>())
const uploading = ref(false)
const searchQuery = ref('')
const savedDevices = ref(new Map<string, SavedDeviceSettings>())
const fileInput = ref<HTMLInputElement | null>(null)

const busy = computed(() => loading.value || uploading.value || savingDevices.value.size > 0)
const enabledCount = computed(() => rows.value.filter(row => row.enabled).length)
const dirtyRows = computed(() => rows.value.filter(isDirty))
const filteredRows = computed(() => {
  const query = searchQuery.value.trim().toLocaleLowerCase()
  if (!query) return rows.value
  return rows.value.filter(row => `${row.name} ${row.device_id}`.toLocaleLowerCase().includes(query))
})

function isDirty(row: DeviceRow) {
  const saved = savedDevices.value.get(row.device_id)
  return !saved || saved.enabled !== row.enabled || saved.delay_seconds !== row.delay_seconds
}

function rememberSaved(rowsToRemember: DeviceRow[]) {
  savedDevices.value = new Map(rowsToRemember.map(row => [
    row.device_id,
    { enabled: row.enabled, delay_seconds: row.delay_seconds }
  ]))
}

function adjustDelay(row: DeviceRow, amount: number) {
  row.delay_seconds = Math.max(1, row.delay_seconds + amount)
}

async function load() {
  loading.value = true
  loaded.value = false
  loadError.value = ''
  const [phoneResult, devicesResult] = await Promise.all([
    systemService.getPhoneSettings(),
    devicesService.listManaged()
  ])
  loading.value = false
  if (!phoneResult.ok) {
    loadError.value = phoneResult.error.message || t('settingsMain.autoAnswer.loadFailed')
    message.error(loadError.value)
    return
  }
  if (!devicesResult.ok) {
    loadError.value = devicesResult.error.message || t('settingsMain.autoAnswer.devicesLoadFailed')
    message.error(loadError.value)
    return
  }
  settings.value = phoneResult.data.auto_answer
  const configured = new Map(settings.value.devices.map(item => [item.device_id, item]))
  const loadedRows = devicesResult.data.devices.map(device => {
    const saved = configured.get(device.id)
    return {
      device_id: device.id,
      name: device.name || device.id,
      enabled: saved?.enabled ?? false,
      delay_seconds: saved && saved.delay_seconds > 0 ? saved.delay_seconds : DEFAULT_AUTO_ANSWER_DELAY_SECONDS
    }
  })
  rows.value = loadedRows
  rememberSaved(loadedRows)
  loaded.value = true
}

async function saveAll() {
  const pending = dirtyRows.value.map(row => ({
    row,
    payload: { enabled: row.enabled, delay_seconds: row.delay_seconds }
  }))
  if (!pending.length) return
  savingDevices.value = new Set(pending.map(item => item.row.device_id))
  const results = []
  for (let start = 0; start < pending.length; start += DEVICE_SAVE_BATCH_SIZE) {
    const batch = pending.slice(start, start + DEVICE_SAVE_BATCH_SIZE)
    results.push(...await Promise.all(batch.map(async item => ({
      ...item,
      result: await systemService.saveAutoAnswerDevice(item.row.device_id, item.payload)
    }))))
  }
  savingDevices.value = new Set()

  const nextSaved = new Map(savedDevices.value)
  const failures: Array<{ name: string; message: string }> = []
  for (const item of results) {
    if (item.result.ok) nextSaved.set(item.row.device_id, item.payload)
    else failures.push({ name: item.row.name, message: item.result.error.message || t('settingsMain.autoAnswer.saveFailed') })
  }
  savedDevices.value = nextSaved
  if (failures.length) {
    const first = failures[0]
    const prefix = failures.length > 1 ? t('settingsMain.autoAnswer.batchFailedPrefix', { count: failures.length }) : ''
    message.error(`${prefix}${first.name}: ${first.message}`)
    return
  }
  message.success(t('settingsMain.autoAnswer.saved', { count: results.length }))
}

async function toggleDevice(row: DeviceRow, value: string | number | boolean) {
  const enabled = value === true
  if (!enabled) return
  if (!settings.value.audio_ready) {
    row.enabled = false
    message.warning(t('settingsMain.autoAnswer.uploadFirst'))
    return
  }
  try {
    await MessageBox.confirm(
      t('settingsMain.autoAnswer.confirmMessage', { name: row.name, seconds: row.delay_seconds }),
      t('settingsMain.autoAnswer.confirmTitle'),
      { type: 'warning', confirmButtonText: t('settingsMain.autoAnswer.continue'), cancelButtonText: t('common.cancel') }
    )
  } catch {
    row.enabled = false
    return
  }
}

async function upload(event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  if (!file || uploading.value) return
  uploading.value = true
  const result = await systemService.uploadAutoAnswerAudio(file)
  uploading.value = false
  input.value = ''
  if (!result.ok) {
    message.error(result.error.message || t('settingsMain.autoAnswer.uploadFailed'))
    return
  }
  settings.value = {
    ...settings.value,
    audio_ready: result.data.audio_ready,
    audio_name: result.data.audio_name
  }
  message.success(t('settingsMain.autoAnswer.audioUpdated'))
}

onMounted(load)
</script>

<template>
  <div class="auto-answer-settings" :aria-busy="busy">
    <div class="auto-answer-heading">
      <div>
        <div class="text-sm font-bold text-[var(--ui-text)]">{{ t('settingsMain.autoAnswer.title') }}</div>
        <div class="text-xs leading-relaxed text-[var(--ui-muted)]">
          {{ t('settingsMain.autoAnswer.description') }}
        </div>
      </div>
    </div>

    <div class="auto-answer-audio">
      <div class="auto-answer-audio-copy">
        <strong>{{ t('settingsMain.autoAnswer.sharedAudio') }}</strong>
        <p>{{ t('settingsMain.autoAnswer.audioHint') }}</p>
        <span :class="settings.audio_ready ? 'is-ready' : 'is-missing'" aria-live="polite">
          {{ settings.audio_ready ? t('settingsMain.autoAnswer.audioReady', { name: settings.audio_name }) : t('settingsMain.autoAnswer.audioMissing') }}
        </span>
      </div>
      <Button variant="outline" class="auto-answer-upload" :loading="uploading" :disabled="!loaded || busy" @click="fileInput?.click()">
        <UploadIcon v-if="!uploading" class="size-4" aria-hidden="true" />
        {{ uploading ? t('settingsMain.autoAnswer.uploading') : t('settingsMain.autoAnswer.chooseAudio') }}
      </Button>
      <input
        ref="fileInput"
        class="auto-answer-file"
        type="file"
        accept=".wav,audio/wav,audio/x-wav,.amr,audio/amr,.amr-wb,.mp3,audio/mpeg"
        :disabled="!loaded || busy"
        @change="upload"
      >
    </div>

    <div v-if="loading" class="auto-answer-state" role="status">{{ t('settingsMain.autoAnswer.loadingDevices') }}</div>
    <div v-else-if="loadError" class="auto-answer-state is-error" role="alert">
      <span>{{ loadError }}</span>
      <Button variant="outline" :disabled="busy" @click="load">{{ t('settingsMain.autoAnswer.reload') }}</Button>
    </div>
    <section v-else-if="loaded && rows.length" class="auto-answer-device-panel" aria-labelledby="auto-answer-device-title">
      <div class="auto-answer-device-toolbar">
        <div class="auto-answer-device-summary">
          <strong id="auto-answer-device-title">{{ t('settingsMain.autoAnswer.perDevice') }}</strong>
          <span>
            {{ t('settingsMain.autoAnswer.summary', { total: rows.length, enabled: enabledCount }) }}
            <template v-if="dirtyRows.length"> · {{ t('settingsMain.autoAnswer.unsaved', { count: dirtyRows.length }) }}</template>
          </span>
        </div>
        <div class="auto-answer-device-actions">
          <InputGroup v-if="rows.length >= DEVICE_SEARCH_THRESHOLD" class="auto-answer-search">
            <InputGroupInput
              v-model="searchQuery"
              clearable
              :aria-label="t('settingsMain.autoAnswer.searchAria')"
              :placeholder="t('settingsMain.autoAnswer.searchPlaceholder')"
            />
          </InputGroup>
          <Button :loading="savingDevices.size > 0" :disabled="busy || !dirtyRows.length" @click="saveAll">
            {{ t('settingsMain.autoAnswer.saveChanges') }}
          </Button>
        </div>
      </div>

      <div class="auto-answer-list-header" aria-hidden="true">
        <span>{{ t('settingsMain.autoAnswer.columnDevice') }}</span>
        <span>{{ t('settingsMain.autoAnswer.columnAutoAnswer') }}</span>
        <span>{{ t('settingsMain.autoAnswer.columnDelay') }}</span>
      </div>
      <div v-if="filteredRows.length" class="auto-answer-device-list" role="list">
        <div
          v-for="row in filteredRows"
          :key="row.device_id"
          class="auto-answer-device-row"
          :class="{ 'is-dirty': isDirty(row) }"
          role="listitem"
        >
          <div class="auto-answer-device-identity">
            <strong :id="`auto-answer-device-${row.device_id}`">{{ row.name }}</strong>
            <span>{{ row.device_id }}</span>
          </div>
          <div class="auto-answer-device-toggle">
            <span class="auto-answer-field-label">{{ t('settingsMain.autoAnswer.columnAutoAnswer') }}</span>
            <Switch
              :model-value="row.enabled"
              :disabled="busy"
              :aria-label="t('settingsMain.autoAnswer.switchAria', { name: row.name })"
              @update:model-value="(value: boolean) => { row.enabled = value; toggleDevice(row, value) }"
            />
          </div>
          <div class="auto-answer-delay-field">
            <span class="auto-answer-field-label">{{ t('settingsMain.autoAnswer.columnDelay') }}</span>
            <div class="auto-answer-delay-stepper" role="group" :aria-label="t('settingsMain.autoAnswer.delayGroupAria', { name: row.name })">
              <Button
                variant="ghost"
                class="auto-answer-stepper-button"
                :disabled="busy || row.delay_seconds <= 1"
                :aria-label="t('settingsMain.autoAnswer.decreaseAria', { name: row.name })"
                @click="adjustDelay(row, -1)"
              >
                <MinusIcon />
              </Button>
              <div class="auto-answer-delay-value">
                <NumberField
                  :id="`auto-answer-delay-${row.device_id}`"
                  v-model="row.delay_seconds"
                  class="auto-answer-delay-input font-mono"
                  input-class="px-0"
                  :min="1"
                  :step="1"
                  :disabled="busy"
                  :controls="false"
                  :aria-label="t('settingsMain.autoAnswer.delaySecondsAria', { name: row.name })"
                />
                <span class="auto-answer-delay-unit">{{ t('settingsMain.autoAnswer.seconds') }}</span>
              </div>
              <Button
                variant="ghost"
                class="auto-answer-stepper-button"
                :disabled="busy"
                :aria-label="t('settingsMain.autoAnswer.increaseAria', { name: row.name })"
                @click="adjustDelay(row, 1)"
              >
                <PlusIcon />
              </Button>
            </div>
          </div>
        </div>
      </div>
      <div v-else class="auto-answer-list-empty">{{ t('settingsMain.autoAnswer.noMatch') }}</div>
    </section>
    <div v-else-if="loaded" class="auto-answer-empty">{{ t('settingsMain.autoAnswer.empty') }}</div>
  </div>
</template>

<style scoped>
.auto-answer-settings { display: grid; gap: 16px; }
.auto-answer-heading { display: flex; align-items: center; justify-content: space-between; gap: 16px; }
.auto-answer-audio, .auto-answer-device-panel { min-width: 0; border: 1px solid var(--ui-border); border-radius: var(--ui-radius-md); background: var(--ui-surface-muted); }
.auto-answer-audio { display: flex; align-items: center; gap: 12px; padding: 16px; }
.auto-answer-audio-copy { flex: 1; min-width: 0; }
.auto-answer-audio strong, .auto-answer-device-panel strong { font-size: var(--ui-font-body-sm); font-weight: 650; color: var(--ui-text); }
.auto-answer-audio p { margin: 4px 0 0; color: var(--ui-text-muted); font-size: 13px; line-height: 1.5; }
.auto-answer-audio span { display: block; margin-top: 8px; font-size: 12px; overflow-wrap: anywhere; }
.auto-answer-audio .is-ready { color: var(--ui-success); }
.auto-answer-audio .is-missing { color: var(--ui-warning); }
.auto-answer-device-panel { container-type: inline-size; overflow: hidden; }
.auto-answer-device-toolbar { display: flex; align-items: center; justify-content: space-between; gap: 16px; padding: 12px 16px; border-bottom: 1px solid var(--ui-border); background: var(--ui-surface); }
.auto-answer-device-summary { min-width: 0; }
.auto-answer-device-summary span { display: block; margin-top: 3px; color: var(--ui-text-muted); font-size: 12px; }
.auto-answer-device-actions { display: flex; align-items: center; gap: 8px; }
.auto-answer-device-actions .auto-answer-search { width: 200px; }
.auto-answer-list-header { display: grid; grid-template-columns: minmax(140px, 1fr) 104px 176px; align-items: center; gap: 16px; padding: 8px 16px; border-bottom: 1px solid var(--ui-border); color: var(--ui-text-muted); font-size: 12px; font-weight: 600; }
.auto-answer-list-header span:nth-child(2) { text-align: center; }
.auto-answer-device-list { max-height: min(440px, 55vh); overflow: auto; scrollbar-gutter: stable; }
.auto-answer-device-row { display: grid; grid-template-columns: minmax(140px, 1fr) 104px 176px; align-items: center; gap: 16px; min-height: 60px; padding: 8px 16px; border-bottom: 1px solid var(--ui-border); }
.auto-answer-device-row.is-dirty { box-shadow: inset 3px 0 0 var(--ui-primary); }
.auto-answer-device-row:last-child { border-bottom: 0; }
.auto-answer-device-identity { min-width: 0; }
.auto-answer-device-identity strong, .auto-answer-device-identity span { display: block; overflow-wrap: anywhere; }
.auto-answer-device-identity span { margin-top: 3px; color: var(--ui-text-muted); font-size: 12px; }
.auto-answer-device-toggle, .auto-answer-delay-field { display: flex; align-items: center; gap: 8px; }
.auto-answer-device-toggle { justify-content: center; }
.auto-answer-field-label { display: none; color: var(--ui-text-muted); font-size: 13px; }
.auto-answer-delay-stepper { display: grid; grid-template-columns: 44px minmax(0, 1fr) 44px; align-items: center; width: 176px; min-height: 44px; box-sizing: border-box; overflow: hidden; border: 1px solid var(--ui-border); border-radius: var(--ui-radius-md); background: var(--ui-surface); }
.auto-answer-delay-stepper:focus-within { border-color: var(--ui-primary); box-shadow: var(--ui-focus); }
.auto-answer-delay-value { min-width: 0; display: flex; align-items: center; justify-content: center; gap: 4px; padding: 0 8px; }
.auto-answer-delay-value .auto-answer-delay-input { width: 5ch; min-width: 0; min-height: 42px; flex: 0 1 5ch; border-radius: 0 !important; box-shadow: none !important; }
.auto-answer-delay-value :deep([data-slot=number-field-content]) { height: 42px; border: 0; border-radius: 0 !important; background: transparent; box-shadow: none !important; }
.auto-answer-delay-stepper :deep([data-slot=number-field-input]) { min-width: 0; color: var(--ui-text); font-weight: 650; font-variant-numeric: tabular-nums; text-align: center; }
.auto-answer-delay-unit { color: var(--ui-text-muted); font-size: 12px; white-space: nowrap; }
.auto-answer-stepper-button { width: 44px; height: 44px; min-height: 44px; margin: 0; padding: 0; border: 0; border-radius: 0; color: var(--ui-text-muted); }
.auto-answer-stepper-button:first-child { border-right: 1px solid var(--ui-border); }
.auto-answer-stepper-button:last-child { border-left: 1px solid var(--ui-border); }
.auto-answer-stepper-button:not(:disabled):hover, .auto-answer-stepper-button:not(:disabled):focus-visible { color: var(--ui-primary); background: var(--ui-surface-muted); }
.auto-answer-state, .auto-answer-empty, .auto-answer-list-empty { padding: 20px; border: 1px dashed var(--ui-border); border-radius: var(--ui-radius-md); color: var(--ui-text-muted); text-align: center; }
.auto-answer-state.is-error { display: flex; align-items: center; justify-content: center; gap: 12px; color: var(--ui-danger); }
.auto-answer-list-empty { border: 0; border-radius: 0; }
.auto-answer-file { display: none; }
:deep([data-slot=button]), :deep([data-slot=number-field]) { min-height: 44px; }
.auto-answer-device-actions :deep([data-slot=input-group]) { min-height: 36px; }
.auto-answer-device-toggle :deep([data-slot=switch]) { position: relative; }
.auto-answer-device-toggle :deep([data-slot=switch])::after { content: ''; position: absolute; inset: -14px -6px; }
@container (max-width: 620px) {
  .auto-answer-list-header { display: none; }
  .auto-answer-device-row { grid-template-columns: minmax(0, 1fr) auto; gap: 6px 16px; min-height: 0; padding-block: 12px; }
  .auto-answer-device-toggle { gap: 10px; }
  .auto-answer-field-label { display: inline; }
  .auto-answer-delay-field { grid-column: 1 / -1; justify-content: space-between; padding-top: 6px; border-top: 1px solid var(--ui-border); }
}
@container (max-width: 360px) {
  .auto-answer-delay-field { align-items: stretch; flex-direction: column; }
  .auto-answer-delay-stepper { grid-template-columns: 44px minmax(0, 1fr) 44px; width: 100%; }
}
@media (max-width: 720px) {
  .auto-answer-audio { align-items: stretch; flex-direction: column; }
  .auto-answer-audio .auto-answer-upload { width: 100%; }
  .auto-answer-device-toolbar, .auto-answer-device-actions { align-items: stretch; flex-direction: column; }
  .auto-answer-device-actions .auto-answer-search, .auto-answer-device-actions > [data-slot=button] { width: 100%; }
  .auto-answer-device-list { max-height: none; overflow: visible; }
  .auto-answer-state.is-error { align-items: stretch; flex-direction: column; }
}
</style>
