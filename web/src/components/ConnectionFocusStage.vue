<script setup lang="ts">
import { computed } from 'vue'
import {
  Checkmark12Regular,
  Dismiss12Regular,
  Open20Regular,
  Subtract12Regular
} from '@vicons/fluent'
import type { DashboardDevice } from '../types/api'
import type { DashboardConnectionStage } from '../utils/dashboardPresentation'
import {
  createDashboardDevicePresentation
} from '../utils/dashboardPresentation'
import WiFiCallingHealth from './WiFiCallingHealth.vue'
import { t } from '../i18n'

const props = defineProps<{
  device?: DashboardDevice
}>()

const emit = defineEmits<{
  (event: 'open', deviceID?: string): void
}>()

const emptyStages: readonly DashboardConnectionStage[] = Object.freeze(['SIM', 'Access', 'Tunnel', 'IMS', 'SMS TX', 'SMS RX'].map(key => ({ key, ready: undefined })))
const presentation = computed(() => props.device ? createDashboardDevicePresentation(props.device) : null)
const stages = computed(() => presentation.value?.stages || emptyStages)
const focusMeta = computed(() => {
  if (!props.device || !presentation.value) return t('dashboard.waitDevice')
  return [presentation.value.operator, props.device.id, presentation.value.connectionType].join(' · ')
})
const focusDetail = computed(() => {
  if (!props.device) return t('dashboard.addDeviceFirst')
  if (!props.device.healthy) return t('dashboard.deviceOffline')
  if (props.device.phone_mode === 'modem_voice') return presentation.value?.connectionDetail
  if (presentation.value?.connectionKind === 'volte') {
    return t('dashboard.viaVolte')
  }
  if (props.device.vowifi_active) return presentation.value?.connectionDetail || t('dashboard.viaWifiIms')
  return t('dashboard.vowifiInactive')
})
const primaryFact = computed(() => {
  if (props.device?.vowifi_active) {
    return {
      label: t('dashboard.linkState'),
      value: presentation.value?.connectionState || t('dashboard.waitState'),
      hint: t('dashboard.wifiCalling')
    }
  }
  return {
    label: t('dashboard.cellularSignal'),
    value: presentation.value?.signal || t('common.unavailable'),
    hint: props.device ? t('dashboard.currentDevice') : t('dashboard.noDevice')
  }
})

function stageStatusLabel(ready: boolean | undefined): string {
  if (ready === true) return t('common.ready')
  if (ready === false) return t('common.failed')
  return t('dashboard.waitState')
}
</script>

<template>
  <section class="connection-stage" :aria-label="t('dashboard.focusAria')">
    <div class="connection-stage-main">
      <header class="connection-stage-heading">
        <h2>{{ presentation?.displayName || t('dashboard.waitingDevice') }}</h2>
        <span
          class="focus-device-status"
          :class="device ? device.healthy ? 'is-online' : 'is-offline' : 'is-idle'"
        >
          <i aria-hidden="true" />
          {{ presentation?.statusLabel || t('dashboard.waitingDevice') }}
        </span>
      </header>

      <p class="focus-state">{{ presentation?.connectionTitle || t('dashboard.waitingDevice') }} · {{ presentation?.connectionState || t('dashboard.noDeviceAvailable') }}</p>
      <p>{{ focusMeta }}</p>
      <small class="focus-detail">{{ focusDetail }}</small>

      <ol
        class="connection-path" role="list"
        :aria-label="t('deviceOps.stage.servicePath')"
      >
        <li
          v-for="stage in stages"
          :key="stage.key"
          class="connection-path-step"
          :class="{
            'is-ready': stage.ready === true,
            'is-failed': stage.ready === false
          }"
        >
          <span aria-hidden="true">
            <Checkmark12Regular v-if="stage.ready === true" />
            <Dismiss12Regular v-else-if="stage.ready === false" />
            <Subtract12Regular v-else />
          </span>
          <small>{{ stage.key }}: {{ stage.pending ? t('deviceOps.stage.pendingVerify') : stageStatusLabel(stage.ready) }}</small>
        </li>
      </ol>
    </div>

    <aside class="connection-stage-aside" :aria-label="t('dashboard.networkFacts')">
      <WiFiCallingHealth
        v-if="device?.vowifi_health && presentation?.connectionKind !== 'volte' && device?.phone_mode !== 'modem_voice'"
        :health="device.vowifi_health"
        mode="summary"
      />
      <dl>
        <div class="focus-fact-primary">
          <dt>{{ primaryFact.label }}</dt>
          <dd :class="{ 'is-tabular': !device?.vowifi_active }">{{ primaryFact.value }}</dd>
          <small>{{ primaryFact.hint }}</small>
        </div>
        <div>
          <dt>{{ t('dashboard.operatorConnect') }}</dt>
          <dd>{{ presentation ? `${presentation.operator} · ${presentation.connectionType}` : t('common.unavailable') }}</dd>
        </div>
        <template v-if="device?.vowifi_active">
          <div>
            <dt>{{ t('dashboard.accessMode') }}</dt>
            <dd>Wi-Fi</dd>
          </div>
          <div>
            <dt>{{ t('dashboard.imsSms') }}</dt>
            <dd>{{ presentation?.connectionState || t('dashboard.waitState') }}</dd>
          </div>
        </template>
        <template v-else>
          <div>
            <dt>{{ t('dashboard.publicV4') }}</dt>
            <dd class="is-address" :title="presentation?.ipv4 || t('common.unassigned')">{{ presentation?.ipv4 || t('common.unassigned') }}</dd>
          </div>
          <div>
            <dt>{{ t('dashboard.publicV6') }}</dt>
            <dd class="is-address" :title="presentation?.ipv6 || t('common.unassigned')">{{ presentation?.ipv6 || t('common.unassigned') }}</dd>
          </div>
        </template>
      </dl>
      <button type="button" class="focus-open-button" @click="emit('open', device?.id)">
        <span>{{ device ? t('dashboard.openWorkspace') : t('dashboard.goDevices') }}</span>
        <Open20Regular aria-hidden="true" />
      </button>
    </aside>
  </section>
</template>

<style scoped>
.connection-stage { display: grid; grid-template-columns: repeat(auto-fit, minmax(min(100%, 340px), 1fr)); gap: 12px 24px; margin-top: 16px; padding: 12px 0; border-block: 1px solid var(--ui-border); }
.connection-stage-main, .connection-stage-aside { min-width: 0; }
.connection-stage-heading { display: flex; flex-wrap: wrap; align-items: baseline; gap: 4px 10px; }
.connection-stage h2 { margin: 0; color: var(--ui-text); font-size: var(--ui-font-section); font-weight: 650; overflow-wrap: anywhere; }
.focus-device-status { display: inline-flex; align-items: center; gap: 6px; color: var(--ui-text-muted); font-size: var(--ui-font-caption); }
.focus-device-status i { width: 7px; height: 7px; border-radius: 50%; background: currentColor; }
.focus-device-status.is-online, .connection-path-step.is-ready { color: var(--ui-success); }
.focus-device-status.is-offline, .connection-path-step.is-failed { color: var(--ui-danger); }
.connection-stage-main p, .focus-detail { margin: 3px 0; color: var(--ui-text-muted); overflow-wrap: anywhere; }
.connection-stage-main .focus-state { margin-top: 7px; color: var(--ui-text); font-weight: 600; }
.focus-detail { font-size: var(--ui-font-caption); }
.connection-path { display: flex; flex-wrap: wrap; gap: 6px 16px; padding: 0; margin: 10px 0 0; list-style: none; }
.connection-path-step { display: flex; align-items: center; gap: 5px; color: var(--ui-text-muted); }
.connection-path-step > span { display: flex; }
.connection-path-step svg { width: 14px; height: 14px; }
.connection-path-step small { font-size: var(--ui-font-caption); }
.connection-stage-aside dl { margin: 0; }
.connection-stage-aside dl > div { display: grid; grid-template-columns: minmax(90px, 1fr) minmax(0, 1.5fr); gap: 2px 10px; padding: 5px 0; border-bottom: 1px solid var(--ui-border-muted); font-size: var(--ui-font-body-sm); }
.connection-stage-aside dt, .connection-stage-aside small { color: var(--ui-text-muted); }
.connection-stage-aside dd { margin: 0; overflow-wrap: anywhere; }
.connection-stage-aside small { grid-column: 2; font-size: var(--ui-font-caption); }
.is-tabular, .is-address { font-variant-numeric: tabular-nums; }
.is-address { font-family: ui-monospace, SFMono-Regular, Menlo, monospace; }
.focus-open-button { display: inline-flex; align-items: center; gap: 6px; min-height: 44px; padding: 0 6px; color: var(--ui-text); text-decoration: underline; text-underline-offset: 3px; cursor: pointer; }
.focus-open-button:hover { color: var(--ui-primary); }
.focus-open-button svg { width: 16px; height: 16px; }
</style>
