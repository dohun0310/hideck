<script setup lang="ts">
import { t } from '../i18n'
import { computed, onMounted, toRef } from 'vue'
import { CardSimIcon, LoaderCircleIcon } from '@lucide/vue'
import type { CardPolicy } from '../types/api'
import { devicesService } from '../services/devices'
import { Badge } from './ui/badge'
import { Button } from './ui/button'
import { Input } from './ui/input'
import { InputGroup, InputGroupInput } from './ui/input-group'
import { message } from './ui/message'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from './ui/select'
import { Switch } from './ui/switch'
import { useCardPolicyToggles, type PolicyMirror, type ToggleResult } from '../composables/useCardPolicyToggles'
import { policyActionOutcome, savedButNotApplied } from '../utils/cardPolicyResult'
import { useCardPolicyFields } from '../composables/useCardPolicyFields'
import { cardsService } from '../services/cards'
import { phoneModeLabel } from '../utils/phoneMode'
import { useUpstreamProxyStore } from '../stores/upstream-proxy'

const props = defineProps<{
  deviceId: string | undefined
  iccid: string | undefined
  policy: CardPolicy | null
  deviceOnline: boolean
  rfLock?: string
}>()

const emit = defineEmits<{
  policyChanged: []
}>()

const canToggle = computed(() => props.deviceOnline && !!props.iccid)
const rfLocked = computed(() => !!props.rfLock)
const canEditPolicy = computed(() => !!props.iccid)

// 上游 policy → 三开关镜像（喂给 composable）
const mirror = computed<PolicyMirror | null>(() =>
  props.policy
    ? {
        network_enabled: props.policy.network_enabled,
        vowifi_enabled: props.policy.vowifi_enabled,
        airplane_enabled: props.policy.airplane_enabled,
        phone_mode: props.policy.phone_mode ?? 'wifi',
        data_strategy: props.policy.data_strategy ?? 'on_demand'
      }
    : null
)

const { ipVersion, apn, vowifiUpstreamProxyID, localPhoneOverride, mwiMode, pending: fieldPending, error: fieldError, errorCode: fieldErrorCode, errorField, saveIPVersion, saveAPN, saveVowifiUpstreamProxy, saveLocalPhoneOverride, saveMWIMode, redetectMWI } =
  useCardPolicyFields(toRef(props, 'policy'), async (patch) => {
    if (!props.iccid) return { ok: false, error: { message: t('esimPolicy.panel.simNotReady') } }
    const r = await cardsService.putPolicy(props.iccid, patch)
    // A proxy change or MWI redetect answers 202 while WiFi calling reconnects;
    // a saved-but-not-applied error is told here too, as the reload that
    // follows may replace the panel and its inline error.
    const notice = policyActionOutcome(r).notice
    if (notice) message[notice.level](notice.message)
    return r
  }, () => emit('policyChanged'))

const upstreamStore = useUpstreamProxyStore()
const upstreamOptions = computed(() => upstreamStore.proxies.filter((proxy) => proxy.enabled))

onMounted(() => {
  void upstreamStore.fetchAll().catch(() => {})
})

function onAPNEnter(event: KeyboardEvent) {
  const target = event.target as HTMLInputElement | null
  target?.blur()
}

function onLocalPhoneEnter(event: KeyboardEvent) {
  const target = event.target as HTMLInputElement | null
  target?.blur()
}

// live 执行器：调设备动作端点，即时生效。network 携带本组件的 ip/apn。
// One result handling for every action of this panel: 202, and a 409 whose
// policy is saved (VOWIFI_START_SUPERSEDED, VOWIFI_OLD_TASK_EXITING), are
// classified by policyActionOutcome; the latter reloads the saved policy.
function outcome(r: { ok: boolean; data?: unknown; error?: { code?: string; message?: string } }): ToggleResult {
  const o = policyActionOutcome(r)
  if (o.notice) message[o.notice.level](o.notice.message)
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
  async applyNetwork(enabled) {
    if (!props.deviceId) return { ok: false }
    const r = enabled
      ? await devicesService.startNetwork(props.deviceId, { ip_version: ipVersion.value, apn: apn.value })
      : await devicesService.stopNetwork(props.deviceId)
    return outcome(r)
  },
  async applyVoWiFi(enabled, next) {
    if (!props.deviceId) return { ok: false }
    const r = enabled
      ? await devicesService.enableVoWiFi(props.deviceId, {
          mode: next.phone_mode,
          data_strategy: next.data_strategy
        })
      : await devicesService.disableVoWiFi(props.deviceId)
    return outcome(r)
  },
  async applyPhoneMode(next) {
    if (!props.deviceId) return { ok: false }
    const r = await devicesService.enableVoWiFi(props.deviceId, {
      mode: next.phone_mode,
      data_strategy: next.data_strategy
    })
    return outcome(r)
  },
  async applyAirplane(enabled) {
    if (!props.deviceId) return { ok: false }
    const r = await devicesService.setFlightMode(props.deviceId, enabled)
    return outcome(r)
  },
  onChanged() {
    emit('policyChanged')
  }
})

const sourceLabel = computed(() => {
  if (!props.policy) return ''
  return props.policy.source === 'user' ? t('esimPolicy.panel.manual') : t('esimPolicy.panel.automatic')
})

const policyStatus = computed(() => {
  if (fieldError.value || networkFailed.value || vowifiFailed.value || airplaneFailed.value) {
    return { tone: 'is-error', label: t('esimPolicy.panel.partialFailure') }
  }
  if (fieldPending.value || networkPending.value || vowifiPending.value || airplanePending.value) {
    return { tone: 'is-pending', label: t('esimPolicy.panel.syncing') }
  }
  return { tone: 'is-saved', label: props.policy ? t('esimPolicy.panel.synced') : t('esimPolicy.panel.waiting') }
})

const policyProjection = computed(() => [
  t('esimPolicy.panel.projectionAirplane', { state: radioMode.value === 'airplane' ? t('esimPolicy.panel.on') : t('esimPolicy.panel.off') }),
  t('esimPolicy.panel.projectionNetwork', { state: local.value.network_enabled ? t('esimPolicy.panel.on') : t('esimPolicy.panel.off') }),
  t('esimPolicy.panel.projectionCalling', { mode: phoneModeLabel(local.value.phone_mode), state: local.value.vowifi_enabled ? t('esimPolicy.panel.on') : t('esimPolicy.panel.off') }),
  `IP ${ipVersion.value.toUpperCase()}`
].join(' · '))

const airplaneHint = computed(() => {
  if (rfLocked.value) {
    return t('esimPolicy.panel.lebaraLock')
  }
  if (wifiCallingLocksRadio.value) {
    return t('esimPolicy.panel.wifiLockHint')
  }
  if (radioMode.value === 'airplane') {
    return t('esimPolicy.panel.airplaneOnHint')
  }
  return t('esimPolicy.panel.airplaneOffHint')
})
</script>

<template>
  <section class="policy-workspace">
    <header class="policy-workspace-header">
      <div class="policy-heading-icon" aria-hidden="true">
        <CardSimIcon class="size-[22px]" />
      </div>
      <div>
        <h2>{{ t('esimPolicy.panel.title') }}</h2>
        <p>{{ t('esimPolicy.panel.summary') }}</p>
      </div>
    </header>

    <!-- 无 ICCID 提示 -->
    <div v-show="!iccid" class="policy-empty-state">
      <CardSimIcon class="policy-empty-icon" aria-hidden="true" />
      <strong>{{ t('esimPolicy.panel.simNotReady') }}</strong>
      <span>{{ t('esimPolicy.panel.noIccid') }}</span>
    </div>

    <!-- 离线提示（有 ICCID 但设备离线） -->
    <div v-show="iccid && !deviceOnline" class="mb-3 px-3 py-2 rounded-[var(--ui-radius-lg)] bg-yellow-50 dark:bg-yellow-900/20 text-xs text-yellow-700 dark:text-yellow-300">
      {{ t('esimPolicy.panel.offline') }}
    </div>

    <!-- v-show keeps the controls mounted while the SIM is missing, so their state survives it. -->
    <div v-show="iccid" class="policy-card">
      <!-- ICCID + 来源 -->
      <div class="policy-card-status">
        <div>
          <span>{{ t('esimPolicy.panel.currentIccid') }}</span>
          <strong>{{ iccid }}</strong>
        </div>
        <div class="policy-status-meta">
          <Badge v-if="sourceLabel" :variant="policy?.source === 'user' ? 'default' : 'secondary'">{{ sourceLabel }}</Badge>
          <span class="policy-sync-state" :class="policyStatus.tone"><i aria-hidden="true" />{{ policyStatus.label }}</span>
        </div>
      </div>

      <div class="policy-setting-list">
        <div class="policy-setting-row">
          <span><strong>{{ t('esimPolicy.panel.ipVersion') }}</strong><small>{{ t('esimPolicy.panel.ipHint') }}</small></span>
          <div class="policy-field-control">
          <Select
            v-model="ipVersion"
            :disabled="!canEditPolicy || fieldPending !== null"
            @change="saveIPVersion"
          >
            <SelectTrigger class="w-full" :aria-label="t('esimPolicy.panel.ipVersion')"><SelectValue /></SelectTrigger>
            <SelectContent>
              <SelectItem value="v4">IPv4</SelectItem>
              <SelectItem value="v6">IPv6</SelectItem>
              <SelectItem value="v4v6">{{ t('esimPolicy.panel.dualStack') }}</SelectItem>
            </SelectContent>
          </Select>
          <small v-if="fieldPending === 'ip_version'">{{ t('esimPolicy.shared.saving') }}</small>
          <div v-if="fieldError && errorField === 'ip_version'" role="alert" class="text-xs text-red-600 dark:text-red-400">
            {{ fieldError }}{{ t('esimPolicy.shared.retrySuffix') }}
          </div>
          </div>
        </div>

        <div class="policy-setting-row">
          <span><strong>APN</strong><small>{{ t('esimPolicy.panel.apnHint') }}</small></span>
          <div class="policy-field-control">
          <Input
            v-model="apn"
            aria-label="APN"
            :placeholder="t('esimPolicy.panel.apnPlaceholder')"
            :disabled="!canEditPolicy || fieldPending !== null"
            @blur="saveAPN"
            @keyup.enter="onAPNEnter"
          />
          <small v-if="fieldPending === 'apn'">{{ t('esimPolicy.shared.saving') }}</small>
          <div v-if="fieldError && errorField === 'apn'" role="alert" class="text-xs text-red-600 dark:text-red-400">
            {{ fieldError }}{{ t('esimPolicy.shared.retrySuffix') }}
          </div>
          </div>
        </div>

        <div class="policy-setting-row">
          <span>
            <strong>{{ t('esimPolicy.shared.localPhone') }}</strong>
            <small>{{ t('esimPolicy.panel.localPhoneHint') }}</small>
          </span>
          <div class="policy-field-control">
          <InputGroup :disabled="!canEditPolicy || fieldPending !== null">
            <InputGroupInput
              v-model="localPhoneOverride"
              :placeholder="t('esimPolicy.shared.phonePlaceholder')"
              :aria-label="t('esimPolicy.shared.localPhone')"
              maxlength="16"
              clearable
              :disabled="!canEditPolicy || fieldPending !== null"
              @blur="saveLocalPhoneOverride"
              @keyup.enter="onLocalPhoneEnter"
            />
          </InputGroup>
          <small v-if="fieldPending === 'local_phone_override'">{{ t('esimPolicy.shared.saving') }}</small>
          <div v-if="fieldError && errorField === 'local_phone_override'" role="alert" class="text-xs text-red-600 dark:text-red-400">
            {{ fieldError }}{{ t('esimPolicy.shared.retrySuffix') }}
          </div>
          </div>
        </div>

        <div class="policy-setting-row">
          <span>
            <strong>{{ t('esimPolicy.panel.proxy') }}</strong>
            <small>{{ t('esimPolicy.panel.proxyHint') }}</small>
          </span>
          <div class="policy-field-control">
            <Select
              v-model="vowifiUpstreamProxyID"
              :disabled="!canEditPolicy || fieldPending !== null"
              @change="saveVowifiUpstreamProxy"
            >
              <SelectTrigger class="w-full" :aria-label="t('esimPolicy.panel.proxy')"><SelectValue /></SelectTrigger>
              <SelectContent>
                <SelectItem value="">{{ t('esimPolicy.panel.proxyByCountry') }}</SelectItem>
                <SelectItem value="direct">{{ t('esimPolicy.panel.proxyDirect') }}</SelectItem>
                <SelectItem
                  v-for="proxy in upstreamOptions"
                  :key="proxy.id"
                  :value="proxy.id"
                >
                  {{ proxy.name || proxy.id }}
                </SelectItem>
              </SelectContent>
            </Select>
            <small v-if="fieldPending === 'vowifi_upstream_proxy_id'">{{ local.vowifi_enabled ? t('esimPolicy.panel.savingAndReconnecting') : t('esimPolicy.shared.saving') }}</small>
            <div v-if="fieldError && errorField === 'vowifi_upstream_proxy_id'" role="alert" class="text-xs text-red-600 dark:text-red-400">
              {{ fieldError }}<template v-if="!savedButNotApplied(fieldErrorCode)">{{ t('esimPolicy.shared.retrySuffix') }}</template>
            </div>
          </div>
        </div>

        <div class="policy-setting-row">
          <span>
            <strong>{{ t('esimPolicy.panel.mwi') }}</strong>
            <small>{{ t('esimPolicy.panel.mwiHint') }}</small>
            <small>{{ t('esimPolicy.panel.mwiRestartHint') }}</small>
          </span>
          <div class="policy-field-control">
            <div class="flex items-center gap-3">
              <Select
                v-model="mwiMode"
                :disabled="!canEditPolicy || fieldPending !== null"
                @change="saveMWIMode"
              >
                <SelectTrigger class="w-full min-w-0 flex-1" :aria-label="t('esimPolicy.panel.mwi')"><SelectValue /></SelectTrigger>
                <SelectContent>
                  <SelectItem value="auto">{{ t('esimPolicy.panel.auto') }}</SelectItem>
                  <SelectItem value="on">{{ t('esimPolicy.panel.on') }}</SelectItem>
                  <SelectItem value="off">{{ t('esimPolicy.panel.off') }}</SelectItem>
                </SelectContent>
              </Select>
              <Button
                v-if="mwiMode === 'on'"
                variant="outline"
                :disabled="!canEditPolicy || fieldPending !== null"
                @click="redetectMWI"
              >{{ t('esimPolicy.panel.redetect') }}</Button>
            </div>
            <small v-if="fieldPending === 'mwi_mode'">{{ t('esimPolicy.shared.saving') }}</small>
            <div v-if="fieldError && errorField === 'mwi_mode'" role="alert" class="text-xs text-red-600 dark:text-red-400">
              {{ fieldError }}<template v-if="!savedButNotApplied(fieldErrorCode)">{{ t('esimPolicy.shared.retrySuffix') }}</template>
            </div>
          </div>
        </div>

        <div class="policy-setting-row" :class="{ 'is-active': radioMode === 'airplane' }">
          <span>
            <strong>{{ t('esimPolicy.panel.airplane') }}</strong>
            <small>{{ airplaneHint }}</small>
          </span>
          <div class="flex items-center gap-2">
            <span v-if="airplaneFailed" class="text-xs text-orange-500 dark:text-orange-400">{{ t('esimPolicy.shared.notApplied') }}</span>
            <LoaderCircleIcon v-if="airplanePending" class="size-4 animate-spin text-[var(--ui-muted)]" aria-hidden="true" />
            <Switch
              :model-value="radioMode === 'airplane'"
              :disabled="!canToggle || airplanePending || wifiCallingLocksRadio || rfLocked"
              :aria-label="t('esimPolicy.panel.airplane')"
              @update:model-value="onAirplaneToggle"
            />
          </div>
        </div>

        <div
          class="policy-setting-row"
          :class="{ 'is-active': local.network_enabled }"
        >
          <span><strong>{{ t('esimPolicy.shared.network') }}</strong><small>{{ t('esimPolicy.panel.networkHint') }}</small></span>
            <div class="flex items-center gap-2">
              <span v-if="networkFailed" class="text-xs text-orange-500 dark:text-orange-400">{{ t('esimPolicy.shared.notApplied') }}</span>
              <LoaderCircleIcon v-if="networkPending" class="size-4 animate-spin text-[var(--ui-muted)]" aria-hidden="true" />
              <Switch
                v-model="local.network_enabled"
                :disabled="!canToggle || radioMode === 'airplane' || networkPending || wifiCallingLocksRadio || rfLocked"
                :aria-label="t('esimPolicy.shared.network')"
                @update:model-value="onNetworkToggle"
              />
          </div>
        </div>

        <div class="policy-setting-row" :class="{ 'is-active': local.phone_mode === 'cellular' || local.phone_mode === 'volte' }">
          <span><strong>{{ t('esimPolicy.shared.callingMode') }}</strong><small>{{ t('esimPolicy.panel.callingModeHint') }}</small></span>
          <div class="policy-field-control">
            <Select
              :model-value="local.phone_mode ?? 'wifi'"
              :disabled="!canToggle || phoneModePending || rfLocked"
              @change="(value) => onPhoneModeChange(String(value))"
            >
              <SelectTrigger class="w-full" :aria-label="t('esimPolicy.shared.callingMode')"><SelectValue /></SelectTrigger>
              <SelectContent>
                <SelectItem value="wifi">WiFi calling</SelectItem>
                <SelectItem value="cellular" :disabled="rfLocked">{{ t('esimPolicy.shared.cellular') }}</SelectItem>
                <SelectItem value="volte" :disabled="rfLocked">VoLTE</SelectItem>
                <SelectItem value="modem_voice" :disabled="rfLocked">{{ t('esimPolicy.shared.modemVoice') }}</SelectItem>
              </SelectContent>
            </Select>
            <small v-if="phoneModePending">{{ t('esimPolicy.panel.switching') }}</small>
            <div v-if="phoneModeFailed" class="text-xs text-orange-500 dark:text-orange-400">{{ t('esimPolicy.panel.switchFailed') }}</div>
          </div>
        </div>

        <div
          class="policy-setting-row"
          :class="{ 'is-active': local.vowifi_enabled }"
        >
          <span>
            <strong>{{ (local.phone_mode ?? 'wifi') === 'wifi' ? t('esimPolicy.shared.start') : t('esimPolicy.shared.phoneService') }}</strong>
            <small>{{ (local.phone_mode ?? 'wifi') === 'wifi'
              ? t('esimPolicy.shared.wifiServiceHint')
              : t('esimPolicy.shared.phoneServiceHint') }}</small>
          </span>
            <div class="flex items-center gap-2">
              <span v-if="vowifiFailed" class="text-xs text-orange-500 dark:text-orange-400">{{ t('esimPolicy.shared.notApplied') }}</span>
              <LoaderCircleIcon v-if="vowifiPending" class="size-4 animate-spin text-[var(--ui-muted)]" aria-hidden="true" />
              <Switch
                v-model="local.vowifi_enabled"
                :disabled="!canToggle || vowifiPending"
                :aria-label="t('esimPolicy.shared.startWifiCalling')"
                @update:model-value="onVoWiFiToggle"
              />
          </div>
        </div>

        <div v-if="(local.phone_mode ?? 'wifi') === 'cellular'" class="policy-setting-row">
          <span><strong>{{ t('esimPolicy.panel.cellularPolicy') }}</strong><small>{{ t('esimPolicy.panel.cellularPolicyHint') }}</small></span>
          <div class="policy-field-control">
            <Select
              :model-value="local.data_strategy ?? 'on_demand'"
              :disabled="!canToggle || phoneModePending || radioMode === 'airplane'"
              @change="(value) => onDataStrategyChange(String(value))"
            >
              <SelectTrigger class="w-full" :aria-label="t('esimPolicy.panel.cellularPolicy')"><SelectValue /></SelectTrigger>
              <SelectContent>
                <SelectItem value="on_demand">{{ t('esimPolicy.shared.onDemand') }}</SelectItem>
                <SelectItem value="always">{{ t('esimPolicy.shared.always') }}</SelectItem>
              </SelectContent>
            </Select>
          </div>
        </div>
      </div>

      <footer class="policy-projection">
        <div><span>{{ t('esimPolicy.panel.projection') }}</span><strong>{{ policyProjection }}</strong></div>
        <small>{{ t('esimPolicy.panel.projectionHint') }}</small>
      </footer>
    </div>
  </section>
</template>

<style scoped>
.policy-workspace-header { margin-bottom: 10px; display: flex; align-items: center; gap: 12px; }
.policy-heading-icon { width: 44px; height: 44px; display: grid; place-items: center; border: 1px solid var(--ui-border); border-radius: var(--ui-radius-md); color: var(--ui-primary); font-size: 22px; }
.policy-card-status > div > span,
.policy-projection span { color: var(--ui-text-muted); font-size: var(--ui-font-caption); }
.policy-workspace-header h2 { margin: 3px 0 0; color: var(--ui-text); font-size: 20px; font-weight: 650; }
.policy-workspace-header p { margin: 3px 0 0; color: var(--ui-text-muted); font-size: var(--ui-font-body-sm); }

.policy-empty-state { min-height: 112px; display: flex; align-items: center; justify-content: center; flex-direction: column; gap: 7px; color: var(--ui-text-muted); }
.policy-empty-icon { width: 28px; height: 28px; color: var(--ui-primary); }
.policy-empty-state strong { color: var(--ui-text); }
.policy-empty-state span { font-size: var(--ui-font-caption); }

.policy-card { min-width: 0; border-block: 1px solid var(--ui-border); }
.policy-card-status { padding: 8px 0; display: flex; align-items: center; justify-content: space-between; gap: 16px; border-bottom: 1px solid var(--ui-border); }
.policy-card-status strong { display: block; margin-top: 4px; color: var(--ui-text); font: var(--ui-font-body-sm) ui-monospace, SFMono-Regular, Menlo, monospace; overflow-wrap: anywhere; }
.policy-status-meta,
.policy-sync-state { display: flex; align-items: center; }
.policy-status-meta { flex-wrap: wrap; justify-content: flex-end; gap: 8px; }
.policy-sync-state { gap: 5px; color: var(--ui-text-muted); font-size: var(--ui-font-caption); }
.policy-sync-state i { width: 6px; height: 6px; border-radius: 50%; background: currentColor; }
.policy-sync-state.is-saved { color: var(--ui-success); }
.policy-sync-state.is-pending { color: var(--ui-warning); }
.policy-sync-state.is-error { color: var(--ui-danger); }

.policy-setting-list { padding: 0; }
.policy-setting-row { min-height: 48px; padding: 7px 0; display: flex; align-items: center; justify-content: space-between; gap: 18px; border-bottom: 1px solid var(--ui-border-muted); }
.policy-setting-row.is-active { background: var(--ui-surface-muted); }
.policy-setting-row > span { min-width: 0; display: flex; flex-direction: column; }
.policy-setting-row > span strong { color: var(--ui-text); font-size: 13px; }
.policy-setting-row > span small { margin-top: 3px; color: var(--ui-text-muted); font-size: var(--ui-font-body-sm); }
.policy-field-control { width: min(360px, 52%); }
.policy-inline-status { color: var(--ui-text); font-size: 13px; font-weight: 650; }
.policy-notice { margin: 0 0 10px; padding: 10px 12px; border-radius: var(--ui-radius-md); font-size: var(--ui-font-body-sm); line-height: 1.45; }
.policy-notice.is-warn { background: color-mix(in srgb, var(--ui-warning) 12%, var(--ui-surface)); color: var(--ui-warning); }
.policy-notice.is-info { background: color-mix(in srgb, var(--ui-primary) 8%, var(--ui-surface)); color: var(--ui-text); }
.policy-field-control > small { color: var(--ui-warning); font-size: var(--ui-font-caption); }

.policy-projection { padding: 8px 0; display: flex; align-items: center; justify-content: space-between; gap: 16px; }
.policy-projection strong { display: block; margin-top: 4px; color: var(--ui-text); font-size: var(--ui-font-body-sm); }
.policy-projection > small { max-width: 280px; color: var(--ui-text-muted); font-size: var(--ui-font-caption); text-align: right; }

@media (max-width: 620px) {
  .policy-workspace-header { align-items: flex-start; }
  .policy-card-status,
  .policy-setting-row,
  .policy-projection { align-items: stretch; flex-direction: column; }
  .policy-status-meta { justify-content: flex-start; }
  .policy-field-control { width: 100%; }
  .policy-projection > small { max-width: none; text-align: left; }
}
</style>