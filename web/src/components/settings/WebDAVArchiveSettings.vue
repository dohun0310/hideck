<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { t } from '../../i18n'
import { Button } from '../ui/button'
import { Checkbox } from '../ui/checkbox'
import { Input } from '../ui/input'
import { PasswordInput } from '../ui/input-group'
import { Label } from '../ui/label'
import { message } from '../ui/message'
import { MessageBox } from '../ui/message-box'
import { NumberField } from '../ui/number-field'
import { Switch } from '../ui/switch'
import { SaveIcon, Trash2Icon } from '@lucide/vue'
import {
  systemService,
  type ArchiveCleanupPreview,
  type ArchiveSettings,
  type ArchiveSettingsPayload,
  type ArchiveStatus,
} from '../../services/system'

const emptyStatus = (): ArchiveStatus => ({
  running: false,
  last_summary: { uploaded: 0, skipped: 0, bytes: 0 },
})

const form = reactive<ArchiveSettingsPayload>({
  enabled: false,
  endpoint: '',
  username: '',
  password: '',
  clear_password: false,
  base_path: 'hideck',
  interval_hours: 24,
  retention_days: 30,
  auto_cleanup: false,
  include_sms: true,
  include_calls: true,
  include_recordings: true,
})
const status = ref<ArchiveStatus>(emptyStatus())
const passwordSet = ref(false)
const cleanupPreview = ref<ArchiveCleanupPreview | null>(null)
const loading = ref(true)
const saving = ref(false)
const testing = ref(false)
const running = ref(false)
const previewing = ref(false)
const cleaning = ref(false)
const savedSnapshot = ref('')

const busy = computed(() => saving.value || testing.value || running.value || previewing.value || cleaning.value || status.value.running)
const contentSelected = computed(() => form.include_sms || form.include_calls || form.include_recordings)
const hasUnsavedChanges = computed(() => savedSnapshot.value !== serializeForm())

function applySettings(settings: ArchiveSettings) {
  Object.assign(form, {
    enabled: settings.enabled,
    endpoint: settings.endpoint,
    username: settings.username,
    password: '',
    clear_password: false,
    base_path: settings.base_path,
    interval_hours: settings.interval_hours,
    retention_days: settings.retention_days,
    auto_cleanup: settings.auto_cleanup,
    include_sms: settings.include_sms,
    include_calls: settings.include_calls,
    include_recordings: settings.include_recordings,
  })
  passwordSet.value = settings.password_set
  status.value = settings.status || emptyStatus()
  savedSnapshot.value = serializeForm()
}

function serializeForm() {
  return JSON.stringify(form)
}

async function loadSettings() {
  loading.value = true
  const result = await systemService.getArchiveSettings()
  loading.value = false
  if (!result.ok) {
    message.error(result.error.message || t('settingsIntegrations.webdavArchive.loadFailed'))
    return
  }
  applySettings(result.data)
}

async function saveSettings() {
  if (!contentSelected.value) {
    message.warning(t('settingsIntegrations.webdavArchive.selectContent'))
    return
  }
  saving.value = true
  const result = await systemService.saveArchiveSettings({ ...form })
  saving.value = false
  if (!result.ok) {
    message.error(result.error.message || t('settingsIntegrations.webdavArchive.saveFailed'))
    return
  }
  applySettings(result.data)
  cleanupPreview.value = null
  message.success(t('settingsIntegrations.webdavArchive.saved'))
}

async function testConnection() {
  testing.value = true
  const result = await systemService.testArchiveSettings({ ...form })
  testing.value = false
  if (!result.ok) {
    message.error(result.error.message || t('settingsIntegrations.webdavArchive.connectionFailed'))
    return
  }
  message.success(t('settingsIntegrations.webdavArchive.connectionSucceeded'))
}

async function runArchive() {
  running.value = true
  const result = await systemService.runArchive()
  running.value = false
  if (!result.ok) {
    message.error(result.error.message || t('settingsIntegrations.webdavArchive.archiveFailed'))
    return
  }
  message.success(t('settingsIntegrations.webdavArchive.archiveCompleted', { uploaded: result.data.uploaded, skipped: result.data.skipped }))
  await loadSettings()
}

async function previewCleanup() {
  previewing.value = true
  const result = await systemService.previewArchiveCleanup()
  previewing.value = false
  if (!result.ok) {
    message.error(result.error.message || t('settingsIntegrations.webdavArchive.previewFailed'))
    return
  }
  cleanupPreview.value = result.data
}

async function confirmCleanup() {
  const preview = cleanupPreview.value
  if (!preview) return
  try {
    await MessageBox.confirm(
      t('settingsIntegrations.webdavArchive.cleanupConfirmMessage', { sms: preview.sms_count, calls: preview.call_count, recordings: preview.recording_count }),
      t('settingsIntegrations.webdavArchive.cleanupConfirmTitle'),
      { confirmButtonText: t('settingsIntegrations.webdavArchive.confirmCleanup'), cancelButtonText: t('common.cancel'), type: 'warning' },
    )
  } catch {
    return
  }
  cleaning.value = true
  const result = await systemService.cleanupArchive(preview.token)
  cleaning.value = false
  if (!result.ok) {
    cleanupPreview.value = null
    message.error(result.error.message || t('settingsIntegrations.webdavArchive.cleanupFailed'))
    return
  }
  cleanupPreview.value = null
  message.success(t('settingsIntegrations.webdavArchive.cleanupCompleted'))
}

function formatBytes(bytes: number) {
  if (bytes < 1024) return `${bytes} B`
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`
  return `${(bytes / 1024 / 1024).toFixed(1)} MB`
}

function formatDate(value?: string) {
  if (!value) return t('settingsIntegrations.webdavArchive.notRun')
  return new Intl.DateTimeFormat(undefined, { dateStyle: 'medium', timeStyle: 'short' }).format(new Date(value))
}

onMounted(loadSettings)
</script>

<template>
  <section class="archive-card" aria-labelledby="webdav-archive-title">
    <div class="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
      <div class="flex min-w-0 items-center gap-3">
        <div class="min-w-0">
          <h2 id="webdav-archive-title" class="archive-title">{{ t('settingsIntegrations.webdavArchive.title') }}</h2>
          <p class="text-xs text-[var(--ui-muted)]">{{ t('settingsIntegrations.webdavArchive.description') }}</p>
        </div>
      </div>
      <div class="flex shrink-0 items-center gap-2">
        <Switch id="archive-enabled" v-model="form.enabled" :disabled="loading || busy" />
        <Label for="archive-enabled" class="font-normal">{{ t('settingsIntegrations.webdavArchive.scheduled') }}</Label>
      </div>
    </div>

    <div v-if="loading" class="mt-6 text-sm text-[var(--ui-muted)]">{{ t('settingsIntegrations.webdavArchive.loading') }}</div>
    <div v-else class="mt-6 grid min-w-0 gap-6 xl:grid-cols-[minmax(0,1.4fr)_minmax(280px,0.6fr)]">
      <div class="grid min-w-0 gap-4 sm:grid-cols-2">
        <label class="archive-field sm:col-span-2">
          <span>{{ t('settingsIntegrations.webdavArchive.endpoint') }}</span>
          <Input v-model="form.endpoint" class="h-10" placeholder="https://dav.example.com/remote.php/dav/files/user" />
        </label>
        <label class="archive-field">
          <span>{{ t('settingsIntegrations.webdavArchive.username') }}</span>
          <Input v-model="form.username" class="h-10" autocomplete="username" />
        </label>
        <div class="archive-field">
          <label for="archive-webdav-password">{{ t('settingsIntegrations.webdavArchive.password') }}</label>
          <PasswordInput
            id="archive-webdav-password"
            v-model="form.password"
            class="h-10"
            autocomplete="new-password"
            :disabled="form.clear_password"
            :placeholder="passwordSet ? t('settingsIntegrations.webdavArchive.keepPassword') : t('settingsIntegrations.webdavArchive.passwordPlaceholder')"
          />
          <div v-if="passwordSet" class="archive-check">
            <Checkbox id="archive-clear-password" v-model="form.clear_password" />
            <Label for="archive-clear-password">{{ t('settingsIntegrations.webdavArchive.clearPassword') }}</Label>
          </div>
        </div>
        <label class="archive-field sm:col-span-2">
          <span>{{ t('settingsIntegrations.webdavArchive.remoteDirectory') }}</span>
          <Input v-model="form.base_path" class="h-10" placeholder="hideck" />
        </label>
        <div class="archive-field">
          <label for="archive-interval-hours">{{ t('settingsIntegrations.webdavArchive.interval') }}</label>
          <NumberField id="archive-interval-hours" v-model="form.interval_hours" :min="1" :max="720" size="lg" />
        </div>
        <div class="archive-field">
          <label for="archive-retention-days">{{ t('settingsIntegrations.webdavArchive.retention') }}</label>
          <NumberField id="archive-retention-days" v-model="form.retention_days" :min="1" :max="3650" size="lg" />
        </div>

        <fieldset class="archive-options sm:col-span-2">
          <legend>{{ t('settingsIntegrations.webdavArchive.content') }}</legend>
          <div class="flex flex-wrap gap-x-8 gap-y-3">
            <div class="archive-check">
              <Checkbox id="archive-include-sms" v-model="form.include_sms" />
              <Label for="archive-include-sms">{{ t('settingsIntegrations.webdavArchive.sms') }}</Label>
            </div>
            <div class="archive-check">
              <Checkbox id="archive-include-calls" v-model="form.include_calls" />
              <Label for="archive-include-calls">{{ t('settingsIntegrations.webdavArchive.callHistory') }}</Label>
            </div>
            <div class="archive-check">
              <Checkbox id="archive-include-recordings" v-model="form.include_recordings" />
              <Label for="archive-include-recordings">{{ t('settingsIntegrations.webdavArchive.callRecordings') }}</Label>
            </div>
          </div>
        </fieldset>

        <div class="archive-actions sm:col-span-2">
          <Button variant="outline" size="lg" :loading="testing" :disabled="busy || !form.endpoint" @click="testConnection">{{ t('settingsIntegrations.webdavArchive.testConnection') }}</Button>
          <Button size="lg" :loading="saving" :disabled="busy || !contentSelected" @click="saveSettings">
            <SaveIcon v-if="!saving" class="size-4" aria-hidden="true" />{{ t('settingsIntegrations.webdavArchive.saveSettings') }}
          </Button>
          <Button variant="outline" size="lg" :loading="running" :disabled="busy || !form.endpoint || hasUnsavedChanges" @click="runArchive">{{ t('settingsIntegrations.webdavArchive.runNow') }}</Button>
          <p v-if="hasUnsavedChanges" class="w-full text-xs text-[var(--ui-muted)]">{{ t('settingsIntegrations.webdavArchive.saveBeforeRunning') }}</p>
        </div>
      </div>

      <aside class="archive-side">
        <div class="archive-status" :class="{ 'archive-status-error': status.last_error }">
          <div class="flex items-center justify-between gap-3">
            <strong>{{ status.running ? t('settingsIntegrations.webdavArchive.archiving') : t('settingsIntegrations.webdavArchive.lastArchive') }}</strong>
            <span>{{ formatDate(status.last_completed_at) }}</span>
          </div>
          <p v-if="status.last_error" class="mt-2 break-words text-red-600 dark:text-red-300">{{ status.last_error }}</p>
          <p v-else class="mt-2 text-[var(--ui-muted)]">
            {{ t('settingsIntegrations.webdavArchive.archiveSummary', { uploaded: status.last_summary.uploaded, skipped: status.last_summary.skipped, size: formatBytes(status.last_summary.bytes) }) }}
          </p>
        </div>

        <div class="archive-cleanup">
          <div class="flex items-start justify-between gap-4">
            <div>
              <strong class="text-sm text-[var(--ui-text)]">{{ t('settingsIntegrations.webdavArchive.cleanupTitle') }}</strong>
              <p class="mt-1 text-xs leading-5 text-[var(--ui-muted)]">{{ t('settingsIntegrations.webdavArchive.cleanupHelp') }}</p>
            </div>
            <label class="flex shrink-0 items-center gap-2 text-xs text-[var(--ui-muted)]">
              <span>{{ t('settingsIntegrations.webdavArchive.autoCleanup') }}</span>
              <Switch v-model="form.auto_cleanup" :disabled="busy" :aria-label="t('settingsIntegrations.webdavArchive.autoCleanupAria')" />
            </label>
          </div>
          <Button variant="outline" class="mt-4 min-h-11 w-full" :loading="previewing" :disabled="busy || hasUnsavedChanges" @click="previewCleanup">{{ t('settingsIntegrations.webdavArchive.previewCleanup') }}</Button>

          <div v-if="cleanupPreview" class="cleanup-preview" aria-live="polite">
            <dl>
              <div><dt>{{ t('settingsIntegrations.webdavArchive.sms') }}</dt><dd>{{ cleanupPreview.sms_count }}</dd></div>
              <div><dt>{{ t('settingsIntegrations.webdavArchive.calls') }}</dt><dd>{{ cleanupPreview.call_count }}</dd></div>
              <div><dt>{{ t('settingsIntegrations.webdavArchive.recordings') }}</dt><dd>{{ cleanupPreview.recording_count }}</dd></div>
              <div><dt>{{ t('settingsIntegrations.webdavArchive.recordingSize') }}</dt><dd>{{ formatBytes(cleanupPreview.recording_bytes) }}</dd></div>
            </dl>
            <Button
              variant="outline"
              class="mt-4 min-h-11 w-full text-destructive"
              :loading="cleaning"
              :disabled="busy || hasUnsavedChanges"
              @click="confirmCleanup"
            >
              <Trash2Icon v-if="!cleaning" class="size-4" aria-hidden="true" />{{ t('settingsIntegrations.webdavArchive.confirmCleanup') }}
            </Button>
          </div>
        </div>
      </aside>
    </div>
  </section>
</template>

<style scoped>
.archive-card { min-width: 0; }
.archive-title { font-size: var(--ui-font-title); font-weight: var(--ui-font-weight-title); color: var(--ui-text); }
.archive-field { display: grid; min-width: 0; gap: 8px; color: var(--ui-text-muted); font-size: 12px; font-weight: 700; }
.archive-options { min-width: 0; padding: 14px 16px; border: 1px solid var(--ui-border); border-radius: var(--ui-radius-lg); }
.archive-check { display: flex; align-items: center; gap: 8px; min-height: 32px; }
.archive-check :deep([data-slot=label]) { color: var(--ui-text); font-size: 14px; font-weight: 400; }
.archive-options legend { padding: 0 6px; color: var(--ui-text-muted); font-size: 12px; font-weight: 700; }
.archive-actions { display: flex; flex-wrap: wrap; gap: 10px; }
.archive-actions > [data-slot=button] { min-height: 44px; }
.archive-side { display: grid; align-content: start; gap: 16px; min-width: 0; }
.archive-status, .archive-cleanup { padding: 12px 0; border-top: 1px solid var(--ui-border); font-size: 13px; }
.archive-status-error { border-color: color-mix(in srgb, var(--destructive) 42%, var(--ui-border)); }
.cleanup-preview { margin-top: 16px; padding-top: 16px; border-top: 1px solid var(--ui-border); }
.cleanup-preview dl { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 10px; }
.cleanup-preview dl div { padding: 10px; border-radius: var(--ui-radius-md); background: var(--ui-surface); }
.cleanup-preview dt { color: var(--ui-muted); font-size: 11px; }
.cleanup-preview dd { margin-top: 4px; color: var(--ui-text); font-weight: 700; }
@media (max-width: 640px) {
  .archive-actions { display: grid; grid-template-columns: 1fr; }
  .archive-actions > [data-slot=button] { width: 100%; }
}
</style>
