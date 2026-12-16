<script setup lang="ts">
import { computed } from 'vue'
import { t } from '../i18n'
import type { DashboardDevice } from '../types/api'
import { createDashboardDevicePresentation } from '../utils/dashboardPresentation'
import WiFiCallingHealth from './WiFiCallingHealth.vue'

const props = defineProps<{ device: DashboardDevice; selected?: boolean }>()
const emit = defineEmits<{ select: []; open: [] }>()
const presentation = computed(() => createDashboardDevicePresentation(props.device))
const connectionDetail = computed(() => {
  if (!props.device.healthy) return t('deviceOps.card.notConnected')
  if (presentation.value.connectionKind === 'volte') return presentation.value.connectionDetail
  if (props.device.vowifi_active) return t('deviceOps.card.vowifiConnected', { type: presentation.value.connectionType })
  if (presentation.value.connectionType === t('common.unavailable')) return t('deviceOps.card.detecting')
  return t('deviceOps.card.typeConnected', { type: presentation.value.connectionType })
})
</script>

<template>
  <div class="device-status-row" :class="{ 'is-selected': selected }">
    <button type="button" class="device-status-select" :aria-pressed="!!selected" @click="emit('select')" @dblclick="emit('open')">
      <span class="row-identity">
        <strong>{{ presentation.displayName }}</strong>
        <small>{{ device.id }} · {{ presentation.operator }}</small>
      </span>
      <span class="row-state" :class="device.healthy ? 'is-online' : 'is-offline'">
        <i aria-hidden="true" />{{ presentation.statusLabel }}
      </span>
      <span class="row-connection">
        <strong>{{ presentation.connectionTitle }}</strong>
        <small>{{ connectionDetail }}</small>
      </span>
      <span v-if="presentation.showsCellularFacts" class="row-signal">
        <small>{{ t('dashboard.cellularSignal') }}</small>
        <strong>{{ presentation.signal }}</strong>
      </span>
    </button>
    <button type="button" class="device-status-open" :aria-label="`${t('dashboard.openWorkspace')}: ${presentation.displayName}`" @click="emit('open')">
      {{ t('dashboard.openWorkspace') }}
    </button>
    <div v-if="presentation.showsCellularFacts || (device.vowifi_health && presentation.connectionKind !== 'volte')" class="row-facts">
      <span v-if="presentation.showsCellularFacts" class="row-addresses" :aria-label="t('deviceOps.card.publicAddress')">
        <span>IPv4 <code>{{ presentation.ipv4 }}</code></span>
        <span>IPv6 <code>{{ presentation.ipv6 }}</code></span>
      </span>
      <WiFiCallingHealth v-if="device.vowifi_health && presentation.connectionKind !== 'volte'" :health="device.vowifi_health" mode="compact" />
    </div>
  </div>
</template>

<style scoped>
.device-status-row { min-width: 0; display: grid; grid-template-columns: minmax(0, 1fr) auto; align-items: start; padding: 4px 10px 4px 4px; border-inline-start: 2px solid transparent; }
.device-status-row.is-selected { border-inline-start-color: var(--ui-text); background: var(--ui-surface-muted); }
.device-status-row:has(.device-status-select:hover) { background: var(--ui-surface-muted); }
.device-status-select { min-width: 0; min-height: 48px; width: 100%; display: grid; grid-template-columns: minmax(0, 1.4fr) minmax(70px, .7fr) minmax(0, 1.5fr) minmax(70px, .65fr); align-items: center; gap: 8px 12px; padding: 5px 8px; text-align: left; cursor: pointer; }
.device-status-select > span { min-width: 0; overflow-wrap: anywhere; }
.device-status-select strong { display: block; font-size: var(--ui-font-body); font-weight: 650; }
.device-status-select small, .row-addresses { display: block; color: var(--ui-text-muted); font-size: var(--ui-font-caption); }
.row-state { display: flex; align-items: center; gap: 6px; font-size: var(--ui-font-body-sm); }
.row-state i { width: 7px; height: 7px; flex: 0 0 7px; border-radius: 50%; background: currentColor; }
.row-state.is-online { color: var(--ui-success); }
.row-state.is-offline { color: var(--ui-danger); }
.row-signal { text-align: end; font-variant-numeric: tabular-nums; }
.device-status-open { margin: 4px 0 4px 8px; min-height: 40px; padding: 4px 10px; border: 1px solid var(--ui-border); border-radius: var(--ui-radius-sm); color: var(--ui-text); background: var(--ui-surface); font-size: var(--ui-font-body-sm); cursor: pointer; }
.device-status-open:hover { color: var(--ui-primary); border-color: currentColor; }
.device-status-select:focus-visible, .device-status-open:focus-visible { outline: 2px solid var(--ui-primary); outline-offset: -2px; }
.row-facts { grid-column: 1 / -1; padding: 0 8px 4px; }
.row-addresses { display: flex; flex-wrap: wrap; gap: 2px 14px; font-variant-numeric: tabular-nums; overflow-wrap: anywhere; }
.row-addresses code { color: var(--ui-text); }
.row-facts :deep(.wifi-health--compact) { padding-inline: 0; background: transparent; border: 0; }
@media (max-width: 690px) {
  .device-status-row { grid-template-columns: minmax(0, 1fr); }
  .device-status-select { grid-template-columns: minmax(0, 1fr) minmax(70px, auto); }
  .row-state { justify-self: end; }
  .row-facts { grid-row: 2; }
  .device-status-open { justify-self: start; min-height: 44px; }
}
</style>
