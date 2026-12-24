<script setup lang="ts">
import { computed } from 'vue'
import EmptyState from './EmptyState.vue'
import ListSkeleton from './ListSkeleton.vue'
import StatusLight from './StatusLight.vue'
import type { DeviceMgmtListItem } from '../types/api'
import { isControlOnline, isRadioRegistered, lifecycleStatusLabel, primaryLifecycleStatus } from '../utils/deviceLifecycle'
import { isWifiCallingEnabled } from '../utils/phoneMode'
import { t } from '../i18n'
import { InputGroup, InputGroupInput } from './ui/input-group'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from './ui/select'

const props = defineProps<{
  loading: boolean
  query: string
  statusFilter: 'all' | 'online' | 'offline'
  sortKey: 'name' | 'signal'
  sortDir: 'asc' | 'desc'
  selectedId: string
  filteredDevices: DeviceMgmtListItem[]
  deviceCount: number
  deviceLimit: number
}>()

const emit = defineEmits<{
  'update:query': [value: string]
  'update:statusFilter': [value: 'all' | 'online' | 'offline']
  'update:sortKey': [value: 'name' | 'signal']
  'update:sortDir': [value: 'asc' | 'desc']
  'select-device': [id: string]
}>()

const modelQuery = computed({
  get: () => props.query,
  set: (value: string) => emit('update:query', value)
})

const modelStatusFilter = computed({
  get: () => props.statusFilter,
  set: (value: 'all' | 'online' | 'offline') => emit('update:statusFilter', value)
})



const modelSortKey = computed({
  get: () => props.sortKey,
  set: (value: 'name' | 'signal') => emit('update:sortKey', value)
})

const modelSortDir = computed({
  get: () => props.sortDir,
  set: (value: 'asc' | 'desc') => emit('update:sortDir', value)
})

const primaryStatus = primaryLifecycleStatus

const registrationText = (d: DeviceMgmtListItem) => {
  const phaseText = lifecycleStatusLabel(d.lifecycle_phase)
  if (phaseText && d.lifecycle_phase !== 'online' && d.lifecycle_phase !== 'offline') return phaseText
  if (isRadioRegistered(d)) {
    return `${d?.modem?.operator || '--'} · ${[d?.modem?.network_duplex, d?.modem?.network_mode].filter(Boolean).join(' ') || '--'}`
  }
  if (!isControlOnline(d)) return t('devices.recoveringControl')
  if (d.registration_state_label === 'searching') return t('devices.searchingNetwork')
  if (d.registration_state_label === 'denied') return t('devices.denied')
  return t('devices.notCamped')
}

const softwarePhoneText = (d: DeviceMgmtListItem) => {
  if (!d?.vowifi_enabled) return ''
  if (d.phone_mode === 'volte') return 'VoLTE'
  return d.phone_mode === 'cellular' ? t('devices.cellularPhone') : 'WiFi calling'
}

const dataNetworkText = (d: DeviceMgmtListItem) => {
  if (isWifiCallingEnabled(d?.phone_mode, d?.vowifi_enabled)) return ''
  if (!d?.network_enabled) return t('devices.dataOff')
  if (!d?.network_connected) return t('devices.dataDisconnected')
  return ''
}

const secondaryStatus = (d: DeviceMgmtListItem) => {
  return [softwarePhoneText(d), registrationText(d), dataNetworkText(d)].filter(Boolean).join(' · ')
}
</script>

<template>
  <aside class="device-list-panel" aria-labelledby="device-rail-title">
    <header class="device-rail-header">
      <h2 id="device-rail-title">{{ t('devices.title') }}</h2>
      <span>{{ filteredDevices.length }} / {{ deviceCount }}</span>
    </header>

    <div class="device-rail-search">
      <InputGroup>
        <InputGroupInput v-model="modelQuery" :aria-label="t('devices.searchPlaceholder')" :placeholder="t('devices.searchPlaceholder')" clearable />
      </InputGroup>
    </div>

    <div class="device-rail-filters">
      <Select v-model="modelStatusFilter">
        <SelectTrigger class="device-rail-select w-full" :aria-label="t('deviceOps.list.statusPlaceholder')">
          <SelectValue />
        </SelectTrigger>
        <SelectContent>
          <SelectItem value="all">{{ t('devices.allStatus') }}</SelectItem>
          <SelectItem value="online">{{ t('devices.onlineOnly') }}</SelectItem>
          <SelectItem value="offline">{{ t('devices.offlineOnly') }}</SelectItem>
        </SelectContent>
      </Select>
      <Select v-model="modelSortKey">
        <SelectTrigger class="device-rail-select w-full" :aria-label="t('deviceOps.list.sortPlaceholder')">
          <SelectValue />
        </SelectTrigger>
        <SelectContent>
          <SelectItem value="name">{{ t('devices.sortName') }}</SelectItem>
          <SelectItem value="signal">{{ t('devices.sortSignal') }}</SelectItem>
        </SelectContent>
      </Select>
      <Select v-model="modelSortDir">
        <SelectTrigger class="device-rail-select w-full" :aria-label="t('deviceOps.list.directionPlaceholder')">
          <SelectValue />
        </SelectTrigger>
        <SelectContent>
          <SelectItem value="asc">{{ t('devices.sortAsc') }}</SelectItem>
          <SelectItem value="desc">{{ t('devices.sortDesc') }}</SelectItem>
        </SelectContent>
      </Select>
    </div>

    <div v-if="deviceLimit > 0" class="device-quota" :class="{ 'is-full': deviceCount >= deviceLimit }">
      <span>{{ t('devices.quota') }}</span>
      <strong>{{ deviceCount }} / {{ deviceLimit }}</strong>
    </div>

    <div class="device-rail-list">
      <ListSkeleton v-if="loading && filteredDevices.length === 0" :rows="8" />

      <EmptyState v-else-if="filteredDevices.length === 0" :title="t('devices.empty')" :subtitle="t('devices.emptyHint')" />

      <ol v-else class="device-list-scroll" role="list" :aria-label="t('devices.railTitle')">
        <li v-for="d in filteredDevices" :key="d.id">
          <button type="button" class="device-list-button" :aria-current="selectedId === d.id ? 'true' : undefined" @click="emit('select-device', d.id)">
            <span class="device-list-row-heading">
              <strong>{{ d.name || d.id }}</strong>
              <span class="device-list-status">
                <StatusLight :tone="primaryStatus(d).tone" size="sm" />
                <span>{{ primaryStatus(d).label }}</span>
              </span>
            </span>
            <small>{{ d.id }} · {{ d.interface || '--' }}</small>
            <small>{{ secondaryStatus(d) }}</small>
          </button>
        </li>
      </ol>
    </div>
  </aside>
</template>

<style scoped>
.device-list-panel { min-width: 0; align-self: start; border-bottom: 1px solid var(--ui-border); }
.device-rail-header { display: flex; align-items: baseline; justify-content: space-between; gap: 8px; padding: 0 0 8px; }
.device-rail-header h2 { margin: 0; color: var(--ui-text); font-size: var(--ui-font-title); font-weight: 650; }
.device-rail-header > span, .device-quota { color: var(--ui-text-muted); font-size: var(--ui-font-body-sm); font-variant-numeric: tabular-nums; }
.device-rail-filters { display: grid; grid-template-columns: minmax(0, 1fr) minmax(0, 1fr); gap: 6px; padding: 6px 0; }
.device-rail-filters .device-rail-select { min-width: 0; }
.device-rail-filters .device-rail-select:first-child { grid-column: 1 / -1; }
.device-quota { display: flex; justify-content: space-between; gap: 4px 8px; padding: 3px 0 8px; }
.device-quota.is-full strong { color: var(--ui-warning); }
.device-list-scroll { max-height: 20rem; overflow-y: auto; margin: 0; padding: 0; list-style: none; scrollbar-width: thin; }
.device-list-scroll > li { border-top: 1px solid var(--ui-border); }
.device-list-button { display: block; width: 100%; min-height: 52px; padding: 7px 8px; text-align: start; border-inline-start: 2px solid transparent; cursor: pointer; }
.device-list-button[aria-current] { border-inline-start-color: var(--ui-text); background: var(--ui-surface-muted); }
.device-list-button:hover { background: var(--ui-surface-muted); }
.device-list-button:focus-visible { outline: 2px solid var(--ui-primary); outline-offset: -2px; }
.device-list-row-heading { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: 3px 8px; }
.device-list-row-heading > strong { color: var(--ui-text); font-weight: 650; overflow-wrap: anywhere; }
.device-list-status { display: flex; align-items: center; gap: 5px; }
.device-list-button small, .device-list-status { color: var(--ui-text-muted); font-size: var(--ui-font-caption); overflow-wrap: anywhere; }
.device-list-button small { display: block; margin-top: 2px; }
@container (min-width: 850px) {
  .device-list-scroll { max-height: max(16rem, calc(100dvh - 260px)); }
}
@media (max-width: 600px) {
  .device-rail-filters .device-rail-select { min-height: 44px; }
  .device-rail-filters :first-child { grid-column: 1 / -1; }
  .device-list-scroll { max-height: 15rem; }
}
</style>
