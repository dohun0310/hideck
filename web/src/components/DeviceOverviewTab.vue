<script setup lang="ts">
import { ref, computed } from 'vue'
import { t } from '../i18n'
import type { DeviceOverviewItem } from '../types/api'
import { isControlOnline, isRadioRegistered, isRecoveryPhase, lifecycleStatusLabel } from '../utils/deviceLifecycle'
import { phoneModeCampsOnCell } from '../utils/phoneMode'
import { displaySignalDbm, hasValidSignalDbm } from '../utils/signalPresentation'
import StatusLight from './StatusLight.vue'
import OperatorSelectionDialog from './OperatorSelectionDialog.vue'
import { Settings24Regular } from '@vicons/fluent'
import type { StatusLightTone } from './statusLight'
import DeviceOverviewConnectionStage from './DeviceOverviewConnectionStage.vue'
import DeviceOverviewIdentityPanel from './DeviceOverviewIdentityPanel.vue'
import WiFiCallingHealth from './WiFiCallingHealth.vue'

const props = defineProps<{
  device: DeviceOverviewItem | null
  simOperatorDisplay: string
  simOperatorCountryCode: string
  trafficSpeedRx: string
  trafficSpeedTx: string
  trafficMinuteRx: string
  trafficMinuteTx: string
  e911Starting: boolean
}>()

const emit = defineEmits<{
  'setup-e911': []
  'refresh': []
}>()

const showOperatorSelection = ref(false)

const trafficStateLabel = computed(() => {
  const status = props.device?.traffic_meta?.status
  if (status === 'waiting_sample') return t('deviceOps.traffic.waitingSample')
  if (status === 'stale') return t('deviceOps.traffic.sampleStale')
  return ''
})

function trafficDisplay(value: string | undefined) {
  return trafficStateLabel.value || value
}

const trafficRxDisplay = computed(() => props.trafficMinuteRx || trafficDisplay(props.device?.traffic?.rx))
const trafficTxDisplay = computed(() => props.trafficMinuteTx || trafficDisplay(props.device?.traffic?.tx))
const trafficDownloadRateDisplay = computed(() => props.trafficSpeedRx || trafficDisplay(props.device?.traffic?.rate) || '--')
const trafficUploadRateDisplay = computed(() => props.trafficSpeedTx || trafficStateLabel.value || '--')

// ---- 蜂窝模式计算属性 ----

function signalMetricDisplay(value: number | null | undefined): number | '--' {
  return typeof value === 'number' && Number.isFinite(value) && value !== 0 && value !== -999
    ? value
    : '--'
}

const signalDbmValue = computed(() => displaySignalDbm(
  props.device?.modem?.signal_dbm,
  props.device?.modem?.signal_rsrp
))

const signalDbmDisplay = computed(() => {
  const dbm = signalDbmValue.value
  return dbm === undefined ? '--' : dbm
})

// 0-5 格
const signalLevel = computed<number>(() => {
  const dbm = signalDbmValue.value
  if (!hasValidSignalDbm(dbm)) return 0
  if (dbm >= -75)  return 5
  if (dbm >= -85)  return 4
  if (dbm >= -95)  return 3
  if (dbm >= -105) return 2
  return 1
})

const signalColor = computed<'green' | 'amber' | 'red' | 'gray'>(() => {
  const dbm = signalDbmValue.value
  if (!hasValidSignalDbm(dbm)) return 'gray'
  if (dbm >= -85)  return 'green'
  if (dbm >= -100) return 'amber'
  return 'red'
})

const signalColorClass = computed(() => ({
  green: 'text-[var(--ui-success)]',
  amber: 'text-[var(--ui-warning)]',
  red:   'text-[var(--ui-danger)]',
  gray:  'text-[var(--ui-muted)]',
}[signalColor.value]))

const signalBarColor = computed(() => ({
  green: 'bg-[var(--ui-success)]',
  amber: 'bg-[var(--ui-warning)]',
  red:   'bg-[var(--ui-danger)]',
  gray:  'bg-[var(--ui-border)]',
}[signalColor.value]))

const controlOnline = computed(() => isControlOnline(props.device))

const isRegistered = computed(() => isRadioRegistered(props.device))

const cellularStatusTone = computed<StatusLightTone>(() => {
  if (isRecoveryPhase(props.device?.lifecycle_phase)) return 'warning'
  if (!controlOnline.value) return 'danger'
  return isRegistered.value ? 'success' : 'warning'
})

const cellularStatusText = computed(() => {
  const phaseText = lifecycleStatusLabel(props.device?.lifecycle_phase)
  if (phaseText && props.device?.lifecycle_phase !== 'online' && props.device?.lifecycle_phase !== 'offline') return phaseText
  if (!controlOnline.value) return props.device?.running ? t('devices.recoveringControl') : t('common.offline')
  if (isRegistered.value) return ''
  if (props.device?.registration_state_label === 'searching') return t('deviceOps.overview.searching')
  if (props.device?.registration_state_label === 'denied') return t('devices.denied')
  return t('devices.notCamped')
})

const isWifiPath = computed(() => !phoneModeCampsOnCell(props.device?.phone_mode))

const networkPanelMessage = computed(() => {
  if (isWifiPath.value) {
    return props.device?.vowifi_enabled ? t('deviceOps.overview.wifiNoCellAddress') : t('deviceOps.overview.wifiOffNoCell')
  }
  if (!props.device?.network_enabled) return t('deviceOps.overview.dataOffCamped')
  if (!props.device?.network_connected) return t('devices.dataDisconnected')
  return ''
})

</script>

<template>
  <div class="device-overview-stack">
    <DeviceOverviewConnectionStage :device="device" />

    <WiFiCallingHealth
      v-if="device?.vowifi_health"
      :health="device.vowifi_health"
      mode="detail"
    />

    <div class="device-overview-facts">

      <section v-if="!isWifiPath" class="overview-fact-panel">
        <h3 class="overview-panel-title">{{ t('deviceOps.overview.cellularRuntime') }}</h3>
        <div class="cellular-runtime">
          <StatusLight :tone="cellularStatusTone" size="sm" />
          <span class="cellular-status">
            <template v-if="isRegistered">
              {{ device?.modem?.operator || '--' }}<template v-if="device?.modem?.network_mode"> · {{ [device?.modem?.network_duplex, device?.modem?.network_mode].filter(Boolean).join(' ') }}</template>
            </template>
            <template v-else>{{ cellularStatusText }}</template>
          </span>
          <button type="button" class="network-selection" @click="showOperatorSelection = true">
            <Settings24Regular aria-hidden="true" />{{ t('deviceOps.overview.networkSelection') }}
          </button>
        </div>
        <div class="cellular-signal">
          <div>
            <strong>{{ t('deviceOps.overview.signalStrength') }}</strong>
            <span class="signal-reading" :class="signalColorClass">{{ signalDbmDisplay }} dBm</span>
          </div>
          <div class="signal-secondary">
            <span>RSRP {{ signalMetricDisplay(device?.modem?.signal_rsrp) }}</span>
            <span>RSRQ {{ signalMetricDisplay(device?.modem?.signal_rsrq) }}</span>
            <span>SINR {{ signalMetricDisplay(device?.modem?.signal_sinr) }}</span>
            <span v-if="device?.modem?.nr5g_signal_sinr !== undefined">NR5G SINR {{ signalMetricDisplay(device?.modem?.nr5g_signal_sinr) }}</span>
          </div>
          <div class="signal-bars" aria-hidden="true">
            <i v-for="i in 5" :key="i" :style="{ height: (i * 18 + 10) + '%' }" :class="i <= signalLevel ? signalBarColor : 'bg-[var(--ui-border)]'" />
          </div>
        </div>
        <div class="space-y-1.5 text-sm text-[var(--ui-text)]">
          <FieldRow :label="t('deviceOps.overview.networkMode')"  :value="[device?.modem?.network_duplex, device?.modem?.network_mode].filter(Boolean).join(' ') || '--'" monospace />
          <FieldRow :label="t('deviceOps.overview.band')"  :value="device?.modem?.radio_band || '--'" monospace />
          <FieldRow :label="t('deviceOps.overview.channel')"  :value="device?.modem?.radio_channel ? String(device.modem.radio_channel) : '--'" monospace />
          <FieldRow :label="t('deviceOps.overview.regStatus')"  :value="device?.modem?.reg_status_text || '--'" monospace />
        </div>
      </section>

      <DeviceOverviewIdentityPanel
        :class="{ 'is-wide': isWifiPath }"
        :device="device"
        :sim-operator-display="simOperatorDisplay"
        :sim-operator-country-code="simOperatorCountryCode"
        :e911-starting="e911Starting"
        @setup-e911="emit('setup-e911')"
      />

      <section class="overview-fact-panel overview-network-panel">
        <h3 class="overview-panel-title">{{ t('deviceOps.overview.addressNetwork') }}</h3>
        <div v-if="networkPanelMessage" class="network-empty">
          {{ networkPanelMessage }}
        </div>
        <div v-else class="network-facts">
          <FieldRow :label="t('deviceOps.overview.privateV4')"     :value="device?.private_ip"           monospace copyable />
          <FieldRow :label="t('deviceOps.overview.privateV6')"   :value="device?.private_ipv6"         monospace copyable wrap />
          <FieldRow :label="t('dashboard.publicV4')"     :value="device?.public_ip"            monospace copyable />
          <FieldRow :label="t('dashboard.publicV6')"   :value="device?.public_ipv6"          monospace copyable wrap />
          <FieldRow :label="t('deviceOps.overview.upload1m')" :value="trafficTxDisplay"             monospace />
          <FieldRow :label="t('deviceOps.overview.download1m')" :value="trafficRxDisplay"             monospace />
          <FieldRow :label="t('deviceOps.overview.downloadRate')"    :value="trafficDownloadRateDisplay"   monospace />
          <FieldRow :label="t('deviceOps.overview.uploadRate')"    :value="trafficUploadRateDisplay"     monospace />
        </div>
      </section>
    </div>

    <!-- 运营商选择弹窗 -->
    <OperatorSelectionDialog
      v-if="device?.id"
      v-model="showOperatorSelection"
      :device-id="device.id"
      @updated="emit('refresh')"
    />
  </div>
</template>

<style scoped>
.device-overview-stack { display: grid; gap: 12px; }
.device-overview-facts { display: grid; grid-template-columns: repeat(auto-fit, minmax(min(100%, 300px), 1fr)); gap: 14px 20px; }
.overview-fact-panel { min-width: 0; padding-top: 8px; border-top: 1px solid var(--ui-border); }
.overview-network-panel { grid-column: 1 / -1; }
.overview-panel-title { margin: 0 0 6px; font-size: var(--ui-font-title); font-weight: 650; }
.cellular-runtime { display: flex; align-items: center; flex-wrap: wrap; gap: 5px 8px; }
.cellular-status { color: var(--ui-text-muted); font-size: var(--ui-font-body-sm); overflow-wrap: anywhere; }
.network-selection { display: inline-flex; align-items: center; gap: 5px; min-height: 44px; margin-inline-start: auto; padding: 0 6px; font-size: var(--ui-font-body-sm); text-decoration: underline; text-underline-offset: 3px; cursor: pointer; }
.network-selection svg { width: 16px; height: 16px; }
.network-selection:hover { color: var(--ui-primary); }
.cellular-signal { display: grid; grid-template-columns: minmax(0, 1fr) auto; align-items: center; gap: 2px 8px; padding: 7px 0; margin: 0 0 6px; border-block: 1px solid var(--ui-border-muted); font-size: var(--ui-font-body-sm); }
.cellular-signal strong { font-weight: 600; margin-inline-end: 8px; }
.signal-reading, .signal-secondary { font-variant-numeric: tabular-nums; }
.signal-secondary { display: flex; flex-wrap: wrap; gap: 0 8px; color: var(--ui-text-muted); font-size: var(--ui-font-caption); }
.signal-bars { grid-column: 2; grid-row: 1 / 3; height: 20px; display: flex; align-items: end; gap: 2px; }
.signal-bars i { width: 3px; border-radius: 1px; }
.network-facts { display: grid; grid-template-columns: repeat(auto-fit, minmax(min(100%, 260px), 1fr)); gap: 4px 20px; font-size: var(--ui-font-body-sm); }
.network-facts :deep(.font-mono) { overflow-wrap: anywhere; }
.network-empty { color: var(--ui-text-muted); }
.device-overview-stack :deep(.wifi-health--detail) { padding: 8px 0; border: 0; border-radius: 0; background: transparent; }
</style>
