<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { ElMessage } from 'element-plus'
import {
  ArrowClockwise24Regular,
  Phone24Regular,
  Save24Regular
} from '@vicons/fluent'
import ErrorState from '../components/ErrorState.vue'
import EmptyState from '../components/EmptyState.vue'
import PageHeader from '../components/PageHeader.vue'
import { t } from '../i18n'
import { devicesService } from '../services/devices'
import { utService, type UtSimservs } from '../services/ut'
import type { AppError } from '../types/domain'
import { createLatestRequestGate } from '../utils/latestRequestGate'
import { deviceSupportsUt } from '../utils/phoneMode'

const devices = ref<{ id: string; name?: string }[]>([])
const managedCount = ref(0)
const deviceId = ref('')
const loading = ref(false)
const saving = ref('')
const listError = ref<AppError | null>(null)
const loadError = ref<AppError | null>(null)
const doc = ref<UtSimservs | null>(null)
const diversionActive = ref(false)
const diversionTarget = ref('')
const restrictionActive = ref(false)
const restrictionOn = ref(false)
const incomingBarring = ref(false)
const outgoingBarring = ref(false)
const deviceRequest = createLatestRequestGate()
const simservsRequest = createLatestRequestGate()

const pageError = computed(() => listError.value || loadError.value)
const canSave = computed(() => !!deviceId.value && !!doc.value && !loading.value && !saving.value)
const identityLabel = computed(() => maskUtIdentity(doc.value?.xui))
const documentVersion = computed(() => doc.value?.etag || t('common.none'))
const emptyTitle = computed(() => t(managedCount.value ? 'messaging.ut.noWifiCallingDevices' : 'messaging.ut.noDevices'))
const emptySubtitle = computed(() => t(managedCount.value ? 'messaging.ut.hintManaged' : 'messaging.ut.hintNone'))

onMounted(() => {
  void loadDevices()
})

watch(deviceId, () => {
  void loadSimservs()
})

async function retry() {
  if (listError.value || !devices.value.length) {
    await loadDevices()
    return
  }
  await loadSimservs()
}

async function loadDevices() {
  const request = deviceRequest.begin()
  loading.value = true
  listError.value = null
  const result = await devicesService.listManaged()
  if (!request.isCurrent()) return
  if (!result.ok) {
    loading.value = false
    listError.value = result.error
    return
  }
  const all = result.data.devices || []
  managedCount.value = all.length
  devices.value = all.filter(deviceSupportsUt).map((device) => ({
    id: device.id,
    name: device.name
  }))
  if (!devices.value.some((device) => device.id === deviceId.value)) {
    deviceId.value = devices.value[0]?.id || ''
    if (deviceId.value) return
  }
  loading.value = false
  if (deviceId.value) await loadSimservs()
}

async function loadSimservs() {
  if (!deviceId.value) {
    loading.value = false
    return
  }
  const request = simservsRequest.begin()
  loading.value = true
  loadError.value = null
  doc.value = null
  const result = await utService.getSimservs(deviceId.value)
  if (!request.isCurrent()) return
  loading.value = false
  if (!result.ok) {
    loadError.value = result.error
    return
  }
  applyDoc(result.data)
}

function maskUtIdentity(xui?: string) {
  const value = (xui || '').trim()
  if (!value) return t('messaging.ut.notRegistered')
  const at = value.lastIndexOf('@')
  if (at <= 4) return t('messaging.ut.registered')
  return value.slice(0, 4) + '***' + value.slice(at)
}

function applyDoc(next: UtSimservs) {
  doc.value = next
  diversionActive.value = !!next.communication_diversion?.active
  diversionTarget.value = next.communication_diversion?.target || ''
  restrictionActive.value = !!next.identity_restriction?.active
  restrictionOn.value = !!next.identity_restriction?.restricted
  incomingBarring.value = !!next.incoming_barring?.active
  outgoingBarring.value = !!next.outgoing_barring?.active
}

async function save(kind: string, payload: Record<string, unknown>) {
  if (!doc.value || !deviceId.value) return
  saving.value = kind
  const result = await utService.putSimservs(deviceId.value, { etag: doc.value.etag, ...payload })
  saving.value = ''
  if (!result.ok) {
    ElMessage.error(utService.message(result.error))
    return
  }
  applyDoc(result.data)
  ElMessage.success(t('messaging.ut.updated'))
}
</script>

<template>
  <div class="app-page ut-page">
    <PageHeader :title="t('ut.title')" :subtitle="t('ut.subtitle')">
      <template #actions>
        <el-button :loading="loading" :disabled="loading" @click="retry">
          <el-icon v-if="!loading"><ArrowClockwise24Regular /></el-icon>
          {{ t('common.refresh') }}
        </el-button>
      </template>
    </PageHeader>

    <section class="ut-workspace">
      <header class="ut-toolbar">
        <div class="ut-device">
          <label for="ut-device">{{ t('messaging.ut.device') }}</label>
          <el-select
            id="ut-device"
            v-model="deviceId"
            :aria-label="t('messaging.ut.deviceAria')"
            :placeholder="t('messaging.selectDevice')"
            :disabled="!devices.length || loading"
          >
            <el-option v-if="!devices.length" :label="t('messaging.ut.noDevicesOption')" value="" />
            <el-option
              v-for="device in devices"
              :key="device.id"
              :label="device.name || device.id"
              :value="device.id"
            />
          </el-select>
        </div>
        <dl class="ut-facts">
          <div><dt>{{ t('messaging.ut.imsIdentity') }}</dt><dd>{{ identityLabel }}</dd></div>
          <div><dt>{{ t('messaging.ut.documentVersion') }}</dt><dd>{{ documentVersion }}</dd></div>
        </dl>
      </header>

      <ErrorState
        v-if="pageError"
        class="ut-alert"
        :title="t('messaging.ut.unavailable')"
        :message="pageError.message"
        :status-code="pageError.status"
        :request-method="pageError.method"
        :request-url="pageError.url"
        :retry-text="t('common.retry')"
        @retry="retry"
      />

      <EmptyState
        v-else-if="!loading && !devices.length"
        compact
        :title="emptyTitle"
        :subtitle="emptySubtitle"
      >
        <template #icon>
          <el-icon><Phone24Regular /></el-icon>
        </template>
      </EmptyState>

      <p v-else-if="loading && !doc" class="ut-loading">{{ t('messaging.ut.loading') }}</p>

      <div v-show="devices.length" class="ut-services">
        <section class="ut-service" aria-labelledby="ut-cdiv-title">
          <header class="ut-service-header">
            <div>
              <h2 id="ut-cdiv-title">{{ t('messaging.ut.cdivTitle') }}</h2>
              <p>{{ t('messaging.ut.cdivDesc') }}</p>
            </div>
          </header>
          <div class="ut-setting-list">
            <div class="ut-setting-row">
              <span>
                <strong>{{ t('messaging.ut.unconditional') }}</strong>
                <small>{{ t('messaging.ut.unconditionalDesc') }}</small>
              </span>
              <el-switch v-model="diversionActive" :disabled="!canSave" :aria-label="t('messaging.ut.unconditional')" />
            </div>
            <div class="ut-setting-row">
              <span>
                <label for="ut-target">{{ t('messaging.ut.target') }}</label>
                <small>{{ t('messaging.ut.targetDesc') }}</small>
              </span>
              <div class="ut-field-control">
                <el-input
                  id="ut-target"
                  v-model="diversionTarget"
                  placeholder="tel:+44…"
                  :disabled="!canSave"
                />
              </div>
            </div>
          </div>
          <footer class="ut-service-footer">
            <small>{{ t('messaging.ut.appliesByNetwork') }}</small>
            <el-button type="primary" :loading="saving === 'cdiv'" :disabled="!canSave" @click="save('cdiv', { communication_diversion: { active: diversionActive, target: diversionTarget } })">
              <el-icon v-if="saving !== 'cdiv'"><Save24Regular /></el-icon>
              {{ t(saving === 'cdiv' ? 'messaging.ut.saving' : 'messaging.ut.saveCdiv') }}
            </el-button>
          </footer>
        </section>

        <section class="ut-service" aria-labelledby="ut-oir-title">
          <header class="ut-service-header">
            <div>
              <h2 id="ut-oir-title">{{ t('messaging.ut.oirTitle') }}</h2>
              <p>{{ t('messaging.ut.oirDesc') }}</p>
            </div>
          </header>
          <div class="ut-setting-list">
            <div class="ut-setting-row">
              <span>
                <strong>{{ t('messaging.ut.restrictionActive') }}</strong>
                <small>{{ t('messaging.ut.restrictionActiveDesc') }}</small>
              </span>
              <el-switch v-model="restrictionActive" :disabled="!canSave" :aria-label="t('messaging.ut.restrictionActive')" />
            </div>
            <div class="ut-setting-row">
              <span>
                <strong>{{ t('messaging.ut.restrictionOn') }}</strong>
                <small>{{ t('messaging.ut.restrictionOnDesc') }}</small>
              </span>
              <el-switch v-model="restrictionOn" :disabled="!canSave" :aria-label="t('messaging.ut.restrictionOn')" />
            </div>
          </div>
          <footer class="ut-service-footer">
            <small>{{ t('messaging.ut.oneAtATime') }}</small>
            <el-button type="primary" :loading="saving === 'oir'" :disabled="!canSave" @click="save('oir', { identity_restriction: { active: restrictionActive, restricted: restrictionOn } })">
              <el-icon v-if="saving !== 'oir'"><Save24Regular /></el-icon>
              {{ t(saving === 'oir' ? 'messaging.ut.saving' : 'messaging.ut.saveOir') }}
            </el-button>
          </footer>
        </section>

        <section class="ut-service" aria-labelledby="ut-barring-title">
          <header class="ut-service-header">
            <div>
              <h2 id="ut-barring-title">{{ t('messaging.ut.barringTitle') }}</h2>
              <p>{{ t('messaging.ut.barringDesc') }}</p>
            </div>
          </header>
          <div class="ut-setting-list">
            <div class="ut-setting-row">
              <span>
                <strong>{{ t('messaging.ut.incoming') }}</strong>
                <small>{{ t('messaging.ut.incomingDesc') }}</small>
              </span>
              <div class="ut-inline-action">
                <el-switch v-model="incomingBarring" :disabled="!canSave" :aria-label="t('messaging.ut.incoming')" />
                <el-button type="primary" :loading="saving === 'icb'" :disabled="!canSave" @click="save('icb', { incoming_barring: { active: incomingBarring } })">
                  {{ t(saving === 'icb' ? 'messaging.ut.saving' : 'messaging.ut.saveIncoming') }}
                </el-button>
              </div>
            </div>
            <div class="ut-setting-row">
              <span>
                <strong>{{ t('messaging.ut.outgoing') }}</strong>
                <small>{{ t('messaging.ut.outgoingDesc') }}</small>
              </span>
              <div class="ut-inline-action">
                <el-switch v-model="outgoingBarring" :disabled="!canSave" :aria-label="t('messaging.ut.outgoing')" />
                <el-button type="primary" :loading="saving === 'ocb'" :disabled="!canSave" @click="save('ocb', { outgoing_barring: { active: outgoingBarring } })">
                  {{ t(saving === 'ocb' ? 'messaging.ut.saving' : 'messaging.ut.saveOutgoing') }}
                </el-button>
              </div>
            </div>
          </div>
        </section>
      </div>
    </section>
  </div>
</template>

<style scoped>
.ut-workspace { min-width: 0; }
.ut-toolbar { padding-block: 12px; display: flex; align-items: end; flex-wrap: wrap; gap: 10px 28px; }
.ut-device { min-width: 0; width: min(280px, 100%); display: grid; gap: 4px; }
.ut-device label, .ut-facts dt, .ut-service-header p, .ut-service-footer small, .ut-loading {
  color: var(--ui-muted); font-size: var(--ui-font-body-sm);
}
.ut-facts { margin: 0; display: flex; flex-wrap: wrap; gap: 6px 20px; }
.ut-facts div { min-width: 0; }
.ut-facts dd { margin: 2px 0 0; color: var(--ui-text); overflow-wrap: anywhere; }
.ut-alert, .ut-loading { margin-block: 12px; }
.ut-services { display: grid; }
.ut-service {
  min-width: 0;
  display: grid;
  grid-template-columns: minmax(156px, 1fr) minmax(0, 3fr);
  align-items: start;
  gap: 0 24px;
  padding-block: 14px;
  border-top: 1px solid var(--ui-border);
}
.ut-service-header { padding-block: 8px; }
.ut-service-header h2 { margin: 0; color: var(--ui-text); font-size: var(--ui-font-title); font-weight: var(--ui-font-weight-title); }
.ut-service-header p { margin: 4px 0 0; }
.ut-setting-list { min-width: 0; }
.ut-setting-row { min-height: 56px; padding-block: 5px; display: flex; align-items: center; justify-content: space-between; gap: 8px 16px; }
.ut-setting-row + .ut-setting-row { border-top: 1px solid var(--ui-border-muted); }
.ut-setting-row > span { min-width: 0; display: grid; gap: 2px; }
.ut-setting-row strong, .ut-setting-row label { color: var(--ui-text); font-size: var(--ui-font-body); font-weight: 600; }
.ut-setting-row small { color: var(--ui-muted); font-size: var(--ui-font-body-sm); }
.ut-field-control { width: min(280px, 50%); }
.ut-inline-action { display: flex; align-items: center; gap: 6px; }
.ut-setting-row :deep(.el-switch) { min-width: 44px; min-height: 44px; justify-content: center; }
.ut-service-footer { grid-column: 2; padding-block-start: 8px; display: flex; align-items: center; justify-content: space-between; flex-wrap: wrap; gap: 6px 12px; }
.ut-service-footer :deep(.el-button), .ut-inline-action :deep(.el-button) { min-height: 40px; }

@media (max-width: 740px) {
  .ut-service { grid-template-columns: minmax(0, 1fr); }
  .ut-service-footer { grid-column: auto; }
  .ut-service-footer :deep(.el-button), .ut-inline-action :deep(.el-button) { min-height: 44px; }
}
@media (max-width: 480px) {
  .ut-setting-row { flex-wrap: wrap; }
  .ut-field-control { width: 100%; }
}
</style>
