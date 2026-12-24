<script setup lang="ts">
import { computed } from 'vue'
import type { DeviceOverviewItem } from '../types/api'
import StatusLight from './StatusLight.vue'
import { lifecycleStatusLabel, primaryLifecycleStatus } from '../utils/deviceLifecycle'
import { useSensitiveVisibility } from '../composables/useSensitiveVisibility'
import { MailIcon, PowerIcon, RefreshCwIcon } from '@lucide/vue'
import { t } from '../i18n'
import { Button } from './ui/button'

const props = defineProps<{
  device: DeviceOverviewItem
  rotating: boolean
  rebooting: boolean
  reconnecting: boolean
  simOperatorDisplay?: string
  simOperatorCountryCode?: string
}>()

const emit = defineEmits<{
  rotateIp: []
  rebootModem: []
  reconnectVowifi: []
  openSms: []
}>()

const status = computed(() => primaryLifecycleStatus(props.device))
const showSensitive = useSensitiveVisibility()

const servingOperator = computed(() => String(props.device.modem?.operator || '').trim())
const simOperator = computed(() => {
  const value = String(props.simOperatorDisplay || '').trim()
  return value && value !== '--' ? value : ''
})
const operatorName = computed(() => servingOperator.value || simOperator.value || t('devices.operatorUnavailable'))
const operatorFlag = computed(() => servingOperator.value ? '' : (props.simOperatorCountryCode || ''))

const identityItems = computed(() => [
  { label: 'IMEI', value: props.device.modem?.imei || t('common.unavailable'), sensitive: true },
  { label: 'ICCID', value: props.device.modem?.iccid || t('common.unavailable'), sensitive: true },
  { label: t('devices.protocol'), value: props.device.backend_mode?.toUpperCase() || t('common.unavailable'), sensitive: false },
  { label: t('devices.iface'), value: props.device.interface || t('common.unavailable'), sensitive: false }
])
</script>

<template>
  <header class="device-workspace-header">
    <div class="device-identity">
      <div class="device-workspace-title-row">
        <h2 id="device-workspace-title" class="device-workspace-title">{{ device.name || device.id }}</h2>
        <span class="device-workspace-status">
          <StatusLight :tone="status.tone" size="sm" />
          {{ lifecycleStatusLabel(device.lifecycle_phase) || status.label }}
        </span>
      </div>
      <p class="device-operator">
        <span class="device-operator-label">{{ t('devices.operator') }}</span>
        <span
          v-if="operatorFlag"
          class="fi device-operator-flag"
          :class="`fi-${operatorFlag}`"
          aria-hidden="true"
        />
        {{ operatorName }}
      </p>
      <dl class="device-workspace-meta">
        <div v-for="item in identityItems" :key="item.label">
          <dt>{{ item.label }}</dt>
          <dd
            :class="{ 'is-sensitive': item.sensitive && !showSensitive }"
            :title="item.sensitive && !showSensitive ? '' : item.value"
          >{{ item.value }}</dd>
        </div>
      </dl>
    </div>

    <div class="device-workspace-actions" :aria-label="t('deviceOps.header.actionsAria')">
      <Button variant="outline" @click="emit('openSms')">
        <MailIcon class="size-4" aria-hidden="true" />
        {{ t('devices.sms') }}
      </Button>
      <Button v-if="device.vowifi_enabled" variant="outline" :loading="reconnecting" @click="emit('reconnectVowifi')">
        <RefreshCwIcon v-if="!reconnecting" class="size-4" aria-hidden="true" />
        {{ t('devices.reconnectVowifi') }}
      </Button>
      <Button v-else variant="outline" :loading="rotating" :disabled="!device.network_connected" @click="emit('rotateIp')">
        <RefreshCwIcon v-if="!rotating" class="size-4" aria-hidden="true" />
        {{ t('devices.rotateIp') }}
      </Button>
      <Button variant="outline" :loading="rebooting" @click="emit('rebootModem')" class="device-reboot-button">
        <PowerIcon v-if="!rebooting" class="size-4" aria-hidden="true" />
        {{ t('devices.reboot') }}
      </Button>
    </div>
  </header>
</template>

<style scoped>
.device-workspace-header { display: grid; gap: 10px; padding-bottom: 10px; border-bottom: 1px solid var(--ui-border); }
.device-identity { min-width: 0; }
.device-workspace-title-row, .device-workspace-status, .device-operator, .device-workspace-actions { display: flex; flex-wrap: wrap; align-items: center; gap: 4px 8px; }
.device-workspace-title { margin: 0; color: var(--ui-text); font-size: var(--ui-font-section); font-weight: 650; overflow-wrap: anywhere; }
.device-workspace-status, .device-operator { color: var(--ui-text-muted); font-size: var(--ui-font-body-sm); }
.device-operator { margin: 3px 0 0; overflow-wrap: anywhere; }
.device-operator-flag { width: 16px; height: 12px; }
.device-workspace-meta { display: grid; grid-template-columns: repeat(auto-fit, minmax(min(100%, 126px), 1fr)); gap: 6px 12px; margin: 8px 0 0; }
.device-workspace-meta div { min-width: 0; }
.device-workspace-meta dt { color: var(--ui-text-muted); font-size: var(--ui-font-caption); }
.device-workspace-meta dd { margin: 0; color: var(--ui-text); font: var(--ui-font-body-sm) ui-monospace, SFMono-Regular, Menlo, monospace; font-variant-numeric: tabular-nums; overflow-wrap: anywhere; }
.device-workspace-meta dd.is-sensitive { filter: blur(5px); user-select: none; }
.device-reboot-button:hover, .device-reboot-button:focus-visible { color: var(--ui-danger); }
@media (max-width: 600px) {
  .device-workspace-actions > button { min-height: 44px; }
}
</style>
