<script setup lang="ts">
import { onMounted, ref, computed } from 'vue'
import { storeToRefs } from 'pinia'
import { useRouter } from 'vue-router'
import DeviceCard from '../components/DeviceCard.vue'
import ConnectionFocusStage from '../components/ConnectionFocusStage.vue'
import EmptyState from '../components/EmptyState.vue'
import ListSkeleton from '../components/ListSkeleton.vue'
import ErrorState from '../components/ErrorState.vue'
import RefreshButton from '../components/RefreshButton.vue'
import TrafficAnalysisPanel from '../components/TrafficAnalysisPanel.vue'
import { usePollingScheduler } from '../composables/usePollingScheduler'
import { useDashboardStore } from '../stores/dashboard'
import type { TrafficRange } from '../services/traffic'
import type { DashboardDevice } from '../types/api'
import { formatDeviceTime } from '../utils/deviceTime'
import { filterDashboardDevices } from '../utils/dashboardPresentation'
import { formatPlmnOperatorLabel, getMccMncIndex, type MccMncRow } from '../utils/mcc-mnc'
import { SearchIcon } from '@lucide/vue'
import { t, useLocale } from '../i18n'
import { Button } from '../components/ui/button'
import { InputGroup, InputGroupAddon, InputGroupInput } from '../components/ui/input-group'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '../components/ui/select'

useLocale()

const dashboard = useDashboardStore()
const router = useRouter()
const {
  devices,
  devicesLoading: loading,
  devicesLastOkAt,
  devicesError,
  analysis,
  analysisLoading,
  analysisLastOkAt,
  analysisError
} = storeToRefs(dashboard)

const analysisRange = ref<TrafficRange>('day')
const searchQuery = ref('')
const statusFilter = ref<'all' | 'online' | 'offline'>('all')
const selectedDeviceID = ref('')
const mccMncIndex = ref<Map<string, MccMncRow> | null>(null)

const labeledDevices = computed(() => devices.value.map((device) => {
  const operator = formatPlmnOperatorLabel(device.operator || '', mccMncIndex.value)
  if (!operator || operator === (device.operator || '')) return device
  return { ...device, operator }
}))
const totalCount = computed(() => devices.value.length)
const onlineCount = computed(() => devices.value.filter(d => d?.healthy).length)

const filteredDevices = computed(() => filterDashboardDevices(labeledDevices.value, {
  query: searchQuery.value,
  status: statusFilter.value
}))

const selectedDevice = computed(() => {
  return labeledDevices.value.find((device) => device.id === selectedDeviceID.value)
    || labeledDevices.value.find((device) => device.healthy)
    || labeledDevices.value[0]
})

async function fetchDevices() {
  await dashboard.fetchDevices()
}

async function fetchTrafficAnalysis() {
  await dashboard.fetchAnalysis(analysisRange.value)
}

function handleAnalysisRangeChange(range: TrafficRange) {
  if (analysisRange.value === range) return
  analysisRange.value = range
  void fetchTrafficAnalysis()
}

function openDeviceOverview(id?: string) {
  const deviceID = String(id || '').trim()
  if (!deviceID) {
    void router.push({ name: 'Devices' })
    return
  }
  void router.push({
    name: 'Devices',
    query: {
      device: deviceID,
      tab: 'overview'
    }
  })
}

function selectDevice(device: DashboardDevice) {
  selectedDeviceID.value = device.id
}

usePollingScheduler(fetchDevices, 5000, {
  immediate: true,
  maxIntervalMs: 30000,
  backgroundIntervalMs: 15000
})
usePollingScheduler(fetchTrafficAnalysis, 60000, {
  immediate: false,
  maxIntervalMs: 300000,
  backgroundIntervalMs: 120000
})

onMounted(() => {
  void getMccMncIndex().then((index) => {
    mccMncIndex.value = index
  })
  const win = window as Window & {
    requestIdleCallback?: (cb: IdleRequestCallback, opts?: IdleRequestOptions) => number
  }
  if (typeof win.requestIdleCallback === 'function') {
    win.requestIdleCallback(() => fetchTrafficAnalysis(), { timeout: 1500 })
  } else {
    setTimeout(fetchTrafficAnalysis, 800)
  }
})
</script>

<template>
  <div class="app-page dashboard-page">
    <header class="dashboard-heading">
      <h1>{{ t('dashboard.title') }}</h1>
      <div class="dashboard-actions">
        <RefreshButton :loading="loading" @click="fetchDevices" />
        <Button variant="outline" @click="openDeviceOverview()">{{ t('dashboard.manageDevices') }}</Button>
      </div>
    </header>

    <ErrorState
      v-if="devicesError"
      class="mb-3"
      :title="t('dashboard.loadFailed')"
      :message="devicesError.message"
      :status-code="devicesError.status"
      :request-method="devicesError.method"
      :request-url="devicesError.url"
      :last-success-at="devicesLastOkAt"
      :retry-text="t('common.retry')"
      @retry="fetchDevices"
    />

    <section class="device-overview-toolbar" :aria-label="t('dashboard.filterAria')">
      <div>
        <h2>{{ t('dashboard.fleetTitle') }}</h2>
        <p class="fleet-meta">
          <span>{{ t('dashboard.showing', { shown: filteredDevices.length, total: totalCount }) }}</span>
          <span>{{ t('dashboard.online') }}: {{ onlineCount }} / {{ totalCount }}</span>
          <span v-if="devicesLastOkAt">{{ t('dashboard.updated') }}: {{ formatDeviceTime(devicesLastOkAt, { clientClock: true }) }}</span>
        </p>
      </div>
      <div v-if="devices.length > 0" class="device-filter-controls">
        <InputGroup>
          <InputGroupInput v-model="searchQuery" clearable :aria-label="t('dashboard.searchPlaceholder')" :placeholder="t('dashboard.searchPlaceholder')" />
          <InputGroupAddon>
            <SearchIcon aria-hidden="true" />
          </InputGroupAddon>
        </InputGroup>
        <Select v-model="statusFilter">
          <SelectTrigger class="device-status-filter" :aria-label="t('deviceOps.list.statusPlaceholder')">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="all">{{ t('dashboard.all') }}</SelectItem>
            <SelectItem value="online">{{ t('dashboard.online') }}</SelectItem>
            <SelectItem value="offline">{{ t('dashboard.offline') }}</SelectItem>
          </SelectContent>
        </Select>
      </div>
    </section>

    <ListSkeleton v-if="loading && devices.length === 0" :rows="4" />

    <section v-else-if="devices.length === 0" class="device-fleet-empty">
      <div>
        <h3>{{ t('dashboard.emptyTitle') }}</h3>
        <p>{{ t('dashboard.emptyHint') }}</p>
      </div>
      <Button variant="outline" :aria-label="t('dashboard.emptyAria')" @click="openDeviceOverview()">{{ t('dashboard.manageDevices') }}</Button>
    </section>
    <EmptyState v-else-if="filteredDevices.length === 0" :title="t('appUi.dashboardNoMatches')" :subtitle="t('appUi.dashboardChangeFilters')" />
    <ol v-else class="device-status-list" role="list" :aria-label="t('appUi.dashboardLiveState')">
      <li v-for="dev in filteredDevices" :key="dev.id">
        <DeviceCard
          :device="dev"
          :selected="selectedDevice?.id === dev.id"
          @select="selectDevice(dev)"
          @open="openDeviceOverview(dev.id)"
        />
      </li>
    </ol>

    <ConnectionFocusStage v-if="selectedDevice" :device="selectedDevice" @open="openDeviceOverview" />

    <TrafficAnalysisPanel
      v-if="devices.length > 0 || !loading"
      class="dashboard-traffic"
      :analysis="analysis"
      :loading="analysisLoading"
      :error="analysisError"
      :last-ok-at="analysisLastOkAt"
      :range="analysisRange"
      mode="global"
      @update:range="handleAnalysisRangeChange"
      @refresh="fetchTrafficAnalysis"
    />
  </div>
</template>

<style scoped>
.dashboard-heading, .dashboard-actions, .device-overview-toolbar, .device-fleet-empty {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 8px 16px;
}
.dashboard-heading { padding-bottom: 12px; margin-bottom: 16px; border-bottom: 1px solid var(--ui-border); }
.dashboard-heading h1 { margin: 0; color: var(--ui-text); font-size: var(--ui-font-page-title); font-weight: 650; }
.dashboard-actions { justify-content: flex-start; gap: 8px; }
.device-overview-toolbar { margin-bottom: 10px; }
.device-overview-toolbar h2 { margin: 0; color: var(--ui-text); font-size: var(--ui-font-section); font-weight: 650; }
.fleet-meta { display: flex; flex-wrap: wrap; gap: 2px 14px; margin: 3px 0 0; color: var(--ui-text-muted); font-size: var(--ui-font-body-sm); font-variant-numeric: tabular-nums; }
.device-filter-controls { display: grid; grid-template-columns: minmax(0, 1fr) auto; gap: 8px; width: min(100%, 360px); }
.device-filter-controls .device-status-filter { width: 128px; }
.device-status-list { margin: 0; padding: 0; list-style: none; border-block: 1px solid var(--ui-border); }
.device-status-list > li + li { border-top: 1px solid var(--ui-border); }
.device-fleet-empty { padding: 16px 12px; border-block: 1px solid var(--ui-border); }
.device-fleet-empty h3 { margin: 0; font-size: var(--ui-font-title); }
.device-fleet-empty p { margin: 4px 0 0; color: var(--ui-text-muted); }
.dashboard-page :deep(button:focus-visible), .dashboard-page select:focus-visible { outline: 2px solid var(--ui-primary); outline-offset: 2px; }
.dashboard-traffic.traffic-analysis-panel { margin-top: 16px !important; padding: 12px 0; border: 0; border-radius: 0; background: transparent; box-shadow: none; }
.dashboard-traffic :deep(.traffic-panel-kicker) { display: none; }
.dashboard-traffic :deep(.traffic-panel-heading h2) { font-size: var(--ui-font-section); }
.dashboard-traffic :deep(.traffic-metrics) { margin: 12px 0; }
.dashboard-traffic :deep(.traffic-metric) { padding: 8px 12px; }
.dashboard-traffic :deep(.traffic-metric strong) { font-size: var(--ui-font-title); font-variant-numeric: tabular-nums; }
@media (max-width: 600px) {
  .dashboard-actions > button, .device-filter-controls { min-height: 44px; }
}
</style>
