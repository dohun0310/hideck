<script setup lang="ts">
import { t } from '../i18n'
import { computed, onMounted, ref } from 'vue'
import { LoaderCircleIcon } from '@lucide/vue'
import type { CardPolicy } from '../types/api'
import { cardsService } from '../services/cards'
import { devicesService } from '../services/devices'
import { ElMessage } from 'element-plus'
import { useCardPolicyToggles, type PolicyMirror, type ToggleResult } from '../composables/useCardPolicyToggles'
import { policyActionOutcome } from '../utils/cardPolicyResult'
import { createLatestRequestGate } from '../utils/latestRequestGate'
import { useCardPolicyFields } from '../composables/useCardPolicyFields'

const props = defineProps<{
  deviceId: string
  iccid: string
  isActiveCard: boolean
  deviceOnline: boolean
}>()

const emit = defineEmits<{
  policyChanged: []
}>()

const policy = ref<CardPolicy | null>(null)
const loadFailed = ref(false)
const loading = ref(false)

// 激活卡 + 设备在线 → live 热切换；否则 stored 存储（激活/上线后生效）
const mode = computed<'live' | 'stored'>(() =>
  props.isActiveCard && props.deviceOnline ? 'live' : 'stored'
)

const hint = computed(() => {
  if (mode.value === 'live') return ''
  if (!props.deviceOnline) return t('esimPolicy.inline.offlineHint')
  return t('esimPolicy.inline.inactiveHint')
})

const mirror = computed<PolicyMirror | null>(() =>
  policy.value
    ? {
        network_enabled: policy.value.network_enabled,
        vowifi_enabled: policy.value.vowifi_enabled,
        airplane_enabled: policy.value.airplane_enabled,
        phone_mode: policy.value.phone_mode ?? 'wifi',
        data_strategy: policy.value.data_strategy ?? 'on_demand'
      }
    : null
)

// Reloads after an action keep the form in place; only the latest request's
// answer is used, so an earlier GET that comes back last does not win.
const policyGate = createLatestRequestGate()

async function loadPolicy() {
  const ticket = policyGate.begin()
  // A retry after a failed load hides the stale form until the policy is back.
  if (!policy.value || loadFailed.value) loading.value = true
  loadFailed.value = false
  const r = await cardsService.getPolicy(props.iccid)
  if (!ticket.isCurrent()) return
  loading.value = false
  if (r.ok) {
    policy.value = r.data
  } else {
    loadFailed.value = true
  }
}

onMounted(loadPolicy)

const {
  localPhoneOverride,
  pending: fieldPending,
  error: fieldError,
  errorField,
  saveLocalPhoneOverride
} = useCardPolicyFields(policy, (patch) => cardsService.putPolicy(props.iccid, patch), () => {
  void loadPolicy()
  emit('policyChanged')
})

function onLocalPhoneEnter(event: KeyboardEvent) {
  const target = event.target as HTMLInputElement | null
  target?.blur()
}

// stored 执行器：PUT 互斥后的完整三元组
async function putTriple(next: PolicyMirror): Promise<ToggleResult> {
  const r = await cardsService.putPolicy(props.iccid, {
    network_enabled: next.network_enabled,
    vowifi_enabled: next.vowifi_enabled,
    airplane_enabled: next.airplane_enabled,
    phone_mode: next.phone_mode,
    data_strategy: next.data_strategy
  })
  return outcome(r)
}

// One result handling for every action of this panel: 202, and a 409 whose
// policy is saved (VOWIFI_START_SUPERSEDED, VOWIFI_OLD_TASK_EXITING), are
// classified by policyActionOutcome; the latter reloads the saved policy.
function outcome(r: { ok: boolean; data?: unknown; error?: { code?: string; message?: string } }): ToggleResult {
  const o = policyActionOutcome(r)
  if (o.notice) ElMessage[o.notice.level](o.notice.message)
  return { ok: o.ok, resync: o.resync }
}

const {
  local,
  networkPending,
  networkFailed,
  vowifiPending,
  vowifiFailed,
  airplanePending,
  airplaneFailed,
  onNetworkToggle,
  onVoWiFiToggle,
  onAirplaneToggle,
  wifiCallingLocksRadio,
  radioMode,
  phoneModePending,
  phoneModeFailed,
  onPhoneModeChange,
  onDataStrategyChange
} = useCardPolicyToggles(mirror, {
  async applyNetwork(enabled, next) {
    if (mode.value === 'stored') return putTriple(next)
    const r = enabled
      ? await devicesService.startNetwork(props.deviceId, {
          ip_version: policy.value?.ip_version || 'v4',
          apn: policy.value?.apn || ''
        })
      : await devicesService.stopNetwork(props.deviceId)
    return outcome(r)
  },
  async applyVoWiFi(enabled, next) {
    if (mode.value === 'stored') return putTriple(next)
    const r = enabled
      ? await devicesService.enableVoWiFi(props.deviceId, {
          mode: next.phone_mode,
          data_strategy: next.data_strategy
        })
      : await devicesService.disableVoWiFi(props.deviceId)
    return outcome(r)
  },
  async applyPhoneMode(next) {
    if (mode.value === 'stored') return putTriple(next)
    const r = await devicesService.enableVoWiFi(props.deviceId, {
      mode: next.phone_mode,
      data_strategy: next.data_strategy
    })
    return outcome(r)
  },
  async applyAirplane(enabled, next) {
    if (mode.value === 'stored') return putTriple(next)
    const r = await devicesService.setFlightMode(props.deviceId, enabled)
    return outcome(r)
  },
  onChanged() {
    // The switches follow the saved policy: a resync needs it reloaded here.
    void loadPolicy()
    emit('policyChanged')
  }
})
</script>

<template>
  <div class="px-4 py-3 bg-[var(--ui-surface-muted)] rounded-[var(--ui-radius-lg)] space-y-3">
    <div v-if="loading" class="text-xs text-[var(--ui-muted)] flex items-center gap-1">
      <el-icon class="animate-spin"><LoaderCircleIcon /></el-icon> {{ t('esimPolicy.inline.loading') }}
    </div>
    <div v-else-if="loadFailed" class="text-xs text-orange-500 flex items-center gap-2">
      {{ t('esimPolicy.inline.loadFailed') }}
      <el-button size="small" text @click="loadPolicy">{{ t('esimPolicy.inline.retry') }}</el-button>
    </div>
    <template v-else>
      <div v-if="hint" class="text-xs text-amber-600 dark:text-amber-400">{{ hint }}</div>
      <div class="grid grid-cols-1 sm:grid-cols-2 gap-2">
        <div class="flex items-center justify-between rounded-[var(--ui-radius-lg)] px-3 py-2 bg-[var(--ui-surface)]">
          <span class="text-sm text-[var(--ui-text)]">{{ t('esimPolicy.shared.airplane') }}<small class="block text-xs text-[var(--ui-muted)] font-normal">{{ wifiCallingLocksRadio ? t('esimPolicy.inline.wifiLocked') : t('esimPolicy.inline.registerWhenOff') }}</small></span>
          <div class="flex items-center gap-2">
            <span v-if="airplaneFailed" class="text-xs text-orange-500">{{ t('esimPolicy.shared.notApplied') }}</span>
            <el-icon v-if="airplanePending" class="animate-spin text-[var(--ui-muted)]"><LoaderCircleIcon /></el-icon>
            <el-switch
              :model-value="radioMode === 'airplane'"
              :disabled="airplanePending || wifiCallingLocksRadio"
              @change="onAirplaneToggle"
            />
          </div>
        </div>
        <div class="flex items-center justify-between rounded-[var(--ui-radius-lg)] px-3 py-2 bg-[var(--ui-surface)]">
          <span class="text-sm text-[var(--ui-text)]">{{ t('esimPolicy.shared.network') }}<small class="block text-xs text-[var(--ui-muted)] font-normal">{{ t('esimPolicy.inline.dataOnly') }}</small></span>
          <div class="flex items-center gap-2">
            <span v-if="networkFailed" class="text-xs text-orange-500">{{ t('esimPolicy.shared.notApplied') }}</span>
            <el-icon v-if="networkPending" class="animate-spin text-[var(--ui-muted)]"><LoaderCircleIcon /></el-icon>
            <el-switch
              v-model="local.network_enabled"
              :disabled="radioMode === 'airplane' || networkPending || wifiCallingLocksRadio"
              @change="onNetworkToggle"
            />
          </div>
        </div>
      </div>
      <div class="grid grid-cols-1 sm:grid-cols-2 gap-2">
        <div class="flex items-center justify-between rounded-[var(--ui-radius-lg)] px-3 py-2 bg-[var(--ui-surface)]">
          <span class="text-sm text-[var(--ui-text)]">{{ t('esimPolicy.shared.callingMode') }}</span>
          <el-select
            :model-value="local.phone_mode ?? 'wifi'"
            size="small"
            style="width: 140px"
            :disabled="phoneModePending"
            @change="onPhoneModeChange"
          >
            <el-option label="WiFi calling" value="wifi" />
            <el-option :label="t('esimPolicy.shared.cellular')" value="cellular" />
            <el-option label="VoLTE" value="volte" />
            <el-option :label="t('esimPolicy.shared.modemVoice')" value="modem_voice" />
          </el-select>
        </div>
        <div
          v-if="(local.phone_mode ?? 'wifi') === 'cellular'"
          class="flex items-center justify-between rounded-[var(--ui-radius-lg)] px-3 py-2 bg-[var(--ui-surface)]"
        >
          <span class="text-sm text-[var(--ui-text)]">{{ t('esimPolicy.inline.dataStrategy') }}</span>
          <el-select
            :model-value="local.data_strategy ?? 'on_demand'"
            size="small"
            style="width: 160px"
            :disabled="phoneModePending || radioMode === 'airplane'"
            @change="onDataStrategyChange"
          >
            <el-option :label="t('esimPolicy.shared.onDemand')" value="on_demand" />
            <el-option :label="t('esimPolicy.shared.always')" value="always" />
          </el-select>
        </div>
      </div>
      <div class="flex items-center justify-between rounded-[var(--ui-radius-lg)] px-3 py-2 bg-[var(--ui-surface)]">
        <span class="text-sm text-[var(--ui-text)]">
          {{ (local.phone_mode ?? 'wifi') === 'wifi' ? t('esimPolicy.shared.start') : t('esimPolicy.shared.phoneService') }}
          <small class="block text-xs text-[var(--ui-muted)] font-normal">{{ (local.phone_mode ?? 'wifi') === 'wifi'
            ? t('esimPolicy.shared.wifiServiceHint')
            : t('esimPolicy.shared.phoneServiceHint') }}</small>
        </span>
        <div class="flex items-center gap-2">
          <span v-if="vowifiFailed" class="text-xs text-orange-500">{{ t('esimPolicy.shared.notApplied') }}</span>
          <el-icon v-if="vowifiPending" class="animate-spin text-[var(--ui-muted)]"><LoaderCircleIcon /></el-icon>
          <el-switch
            v-model="local.vowifi_enabled"
            :disabled="vowifiPending"
            :aria-label="t('esimPolicy.shared.startWifiCalling')"
            @change="onVoWiFiToggle"
          />
        </div>
      </div>
      <div class="rounded-[var(--ui-radius-lg)] px-3 py-2 bg-[var(--ui-surface)]">
        <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-2">
          <span class="text-sm text-[var(--ui-text)]">
            {{ t('esimPolicy.shared.localPhone') }}
            <small class="block text-xs text-[var(--ui-muted)] font-normal">{{ t('esimPolicy.inline.localPhoneHint') }}</small>
          </span>
          <el-input
            v-model="localPhoneOverride"
            class="w-full sm:!w-[240px]"
            :placeholder="t('esimPolicy.shared.phonePlaceholder')"
            maxlength="16"
            clearable
            :disabled="fieldPending !== null"
            @blur="saveLocalPhoneOverride"
            @keyup.enter="onLocalPhoneEnter"
          />
        </div>
        <div v-if="fieldPending === 'local_phone_override'" class="mt-1 text-xs text-[var(--ui-muted)]">{{ t('esimPolicy.shared.saving') }}</div>
        <div v-if="fieldError && errorField === 'local_phone_override'" role="alert" class="mt-1 text-xs text-orange-500">
          {{ fieldError }}{{ t('esimPolicy.shared.retrySuffix') }}
        </div>
      </div>
      <div class="text-xs leading-5 text-[var(--ui-muted)]">
        <template v-if="wifiCallingLocksRadio">{{ t('esimPolicy.inline.wifiRadioHint') }}</template>
        <template v-else-if="radioMode === 'airplane'">{{ t('esimPolicy.inline.airplaneRadioHint') }}</template>
        <template v-else-if="(local.phone_mode ?? 'wifi') === 'cellular'">
          {{ local.network_enabled
            ? t('esimPolicy.inline.cellularDataOn')
            : t('esimPolicy.inline.cellularDataOff') }}
        </template>
        <template v-else-if="(local.phone_mode ?? 'wifi') === 'volte'">
          {{ t('esimPolicy.inline.volteHint') }}
        </template>
        <template v-else-if="local.phone_mode === 'modem_voice'">{{ t('esimPolicy.inline.modemHint') }}</template>
        <template v-else>{{ t('esimPolicy.inline.registeredHint') }}</template>
      </div>
      <div v-if="phoneModeFailed" class="text-xs text-orange-500">{{ t('esimPolicy.inline.callingModeFailed') }}</div>
    </template>
  </div>
</template>
