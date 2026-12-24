<script setup lang="ts">
import { computed, ref, shallowRef, watchEffect } from 'vue'
import ErrorState from './ErrorState.vue'
import RefreshButton from './RefreshButton.vue'
import { Button } from './ui/button'
import { LoadingOverlay } from './ui/loading-overlay'
import { Table, TableBody, TableCell, TableEmpty, TableHead, TableHeader, TableRow } from './ui/table'
import { ToggleGroup, ToggleGroupItem } from './ui/toggle-group'
import { t } from '../i18n'
import type { AppError } from '../types/domain'
import type { TrafficAnalysis, TrafficRange } from '../services/traffic'
import { formatDeviceDate, formatDeviceDateTime, formatDeviceMonthDay, formatDeviceTime } from '../utils/deviceTime'

function readThemeColor(token: string, fallback: string) {
  if (typeof document === 'undefined') return fallback
  return getComputedStyle(document.documentElement).getPropertyValue(token).trim() || fallback
}

function readFontFamily() {
  if (typeof document === 'undefined') return 'sans-serif'
  return getComputedStyle(document.body).fontFamily || 'sans-serif'
}

function tooltipText(className: string, text: string, tag: 'div' | 'span' = 'div') {
  const element = document.createElement(tag)
  element.className = className
  element.textContent = text
  return element
}

function tooltipRow(label: string, value: string, className = '') {
  const row = document.createElement('div')
  row.className = `flex justify-between gap-4 text-xs ${className}`
  row.append(tooltipText('', label, 'span'), tooltipText('font-mono', value, 'span'))
  return row
}

type TrafficAnalysisMode = 'global' | 'device'
type TooltipParam = {
  axisValue?: string | number
  dataIndex?: number
  seriesName?: string
  value?: string | number
  color?: string
}

type EChartsCoreModule = {
  use: (components: unknown[]) => void
}

type EChartsRendererModule = {
  CanvasRenderer?: unknown
}

type EChartsChartsModule = {
  LineChart?: unknown
}

type EChartsComponentsModule = {
  GridComponent?: unknown
  TooltipComponent?: unknown
  LegendComponent?: unknown
  DataZoomComponent?: unknown
}

type VueEChartsModule = {
  default: unknown
}

const props = withDefaults(defineProps<{
  analysis: TrafficAnalysis
  loading?: boolean
  error?: AppError | null
  lastOkAt?: number | null
  range: TrafficRange
  mode: TrafficAnalysisMode
  title?: string
  subtitle?: string
  disabled?: boolean
  deviceLabel?: string
  compact?: boolean
}>(), {
  disabled: false,
  compact: false
})

const emit = defineEmits<{
  (e: 'update:range', value: TrafficRange): void
  (e: 'refresh'): void
}>()

const VChartComp = shallowRef<unknown>(null)
const chartLoadError = ref<string | null>(null)
const chartLoading = ref(false)
const detailsVisible = ref(false)
let chartInitPromise: Promise<void> | null = null

function formatChartLoadError(err: unknown) {
  if (err instanceof Error) return `${err.name}: ${err.message}`
  if (typeof err === 'string') return err
  try {
    return JSON.stringify(err) || t('proxyTraffic.traffic.chartLoadFailed')
  } catch {
    return t('proxyTraffic.traffic.chartLoadFailed')
  }
}

// In Vite dev mode, dependency re-optimization invalidates the old ?v=hash.
// A lazy chart import can race with this; retrying usually gets the new hash.
// Production builds do not re-optimize dependencies, so there is no global handler.
const CHUNK_LOAD_ERROR_PATTERN =
  /Loading chunk|ChunkLoadError|dynamically imported module|Importing a module script failed|Failed to fetch dynamically imported module/i

function isChunkLoadLikeError(err: unknown) {
  const msg = err instanceof Error ? err.message : typeof err === 'string' ? err : ''
  return CHUNK_LOAD_ERROR_PATTERN.test(msg)
}

async function ensureChartLoaded() {
  if (VChartComp.value) return

  const maxAttempts = 2
  for (let attempt = 1; attempt <= maxAttempts; attempt++) {
    if (!chartInitPromise) {
      chartLoading.value = true
      chartLoadError.value = null
      chartInitPromise = (async () => {
        const [core, renderers, charts, comps, vueEcharts] = await Promise.all([
          import('echarts/core'),
          import('echarts/renderers'),
          import('echarts/charts'),
          import('echarts/components'),
          import('vue-echarts')
        ])
        const coreMod = core as unknown as EChartsCoreModule
        const rendererMod = renderers as unknown as EChartsRendererModule
        const chartMod = charts as unknown as EChartsChartsModule
        const compMod = comps as unknown as EChartsComponentsModule
        const vueEchartsMod = vueEcharts as unknown as VueEChartsModule
        coreMod.use([
          rendererMod.CanvasRenderer,
          chartMod.LineChart,
          compMod.GridComponent,
          compMod.TooltipComponent,
          compMod.LegendComponent,
          compMod.DataZoomComponent
        ])
        VChartComp.value = vueEchartsMod.default
      })()
    }

    try {
      await chartInitPromise
      chartLoading.value = false
      return
    } catch (err) {
      chartInitPromise = null
      if (attempt < maxAttempts && isChunkLoadLikeError(err)) {
        await new Promise((resolve) => setTimeout(resolve, 400))
        continue
      }
      chartLoadError.value = formatChartLoadError(err)
      chartLoading.value = false
      return
    }
  }
}

const analysisBuckets = computed(() => props.analysis.buckets || [])
const analysisChartData = computed(() => props.analysis.chart)

function formatBytes(bytes: unknown) {
  const v = Number(bytes) || 0
  const units = ['B', 'KB', 'MB', 'GB', 'TB']
  let val = v
  let i = 0
  while (val >= 1024 && i < units.length - 1) {
    val /= 1024
    i++
  }
  return `${val.toFixed(i === 0 ? 0 : 2)} ${units[i]}`
}

function formatTrafficAxisTime(periodStart: unknown, fallback: string) {
  if (typeof periodStart !== 'string') return fallback
  if (props.range === 'day') return formatDeviceTime(periodStart, { fallback }).slice(0, 5)
  return formatDeviceMonthDay(periodStart, { fallback })
}

function formatTrafficTooltipTime(periodStart: unknown, fallback: string | number | undefined) {
  const fallbackText = String(fallback ?? '')
  if (typeof periodStart !== 'string') return fallbackText
  if (props.range === 'day') return formatDeviceDateTime(periodStart, { fallback: fallbackText }).slice(0, 16)
  return formatDeviceDate(periodStart, { fallback: fallbackText })
}

function formatTrafficBucketTime(bucket: { period_start?: string; bucket?: string }) {
  const fallback = bucket?.bucket || ''
  if (!bucket?.period_start) return fallback
  if (props.range === 'day') return formatDeviceDateTime(bucket.period_start, { fallback }).slice(0, 16)
  return formatDeviceDate(bucket.period_start, { fallback })
}

const analysisTotal = computed(() => {
  const rx = analysisBuckets.value.reduce((sum, bucket) => sum + (Number(bucket.rx_bytes) || 0), 0)
  const tx = analysisBuckets.value.reduce((sum, bucket) => sum + (Number(bucket.tx_bytes) || 0), 0)
  return { rx, tx, total: rx + tx }
})

const rangeText = computed(() => {
  const map: Record<TrafficRange, string> = {
    day: t('proxyTraffic.traffic.rangeDay'),
    week: t('proxyTraffic.traffic.rangeWeek'),
    month: t('proxyTraffic.traffic.rangeMonth')
  }
  return map[props.range] || t('proxyTraffic.traffic.rangePeriod')
})

function pickUnit(maxBytes: number) {
  const gb = 1024 * 1024 * 1024
  const mb = 1024 * 1024
  const kb = 1024
  if (maxBytes >= gb) return { label: 'GB', divisor: gb, decimals: 2 }
  if (maxBytes >= mb) return { label: 'MB', divisor: mb, decimals: 2 }
  if (maxBytes >= kb) return { label: 'KB', divisor: kb, decimals: 2 }
  return { label: 'B', divisor: 1, decimals: 0 }
}

const chartSeriesSnapshot = computed(() => {
  const chart = analysisChartData.value
  if (!chart) return null

  const timestamps = Array.isArray(chart.timestamps) ? chart.timestamps : []
  const periodStarts = Array.isArray(chart.period_starts) ? chart.period_starts : []
  const displayTimestamps = timestamps.map((label, idx) =>
    formatTrafficAxisTime(periodStarts[idx], String(label || ''))
  )

  const totalBytesByTs = timestamps.map((_, idx) =>
    chart.devices.reduce((sum, dev) => sum + Number(chart.series[dev]?.[idx] || 0), 0)
  )

  return {
    timestamps: displayTimestamps,
    periodStarts,
    devices: chart.devices,
    series: chart.series,
    totalBytesByTs
  }
})

const hasChartData = computed(() => {
  const snapshot = chartSeriesSnapshot.value
  if (!snapshot) return false
  if (snapshot.timestamps.length === 0) return false
  if (props.mode === 'device') {
    return snapshot.totalBytesByTs.some(v => v > 0)
  }
  return snapshot.devices.length > 0 && snapshot.totalBytesByTs.some(v => v > 0)
})

const deviceSeriesName = computed(() => {
  const label = String(props.deviceLabel || '').trim()
  if (label) return label
  return analysisChartData.value?.devices?.[0] || t('proxyTraffic.traffic.currentDevice')
})

const panelClass = computed(() => [
  'traffic-analysis-panel overflow-hidden',
  props.mode === 'device' ? 'ui-panel-muted' : 'ui-card is-global',
  props.compact ? 'is-compact' : ''
])

const chartOption = computed(() => {
  const snapshot = chartSeriesSnapshot.value
  if (!snapshot || !hasChartData.value) return null

  const { timestamps, devices, series, totalBytesByTs } = snapshot
  const maxBytes = Math.max(0, ...totalBytesByTs)
  const unit = pickUnit(maxBytes)

  if (props.compact && props.mode === 'global') {
    const rxBytes = analysisBuckets.value.map((bucket) => Number(bucket.rx_bytes) || 0)
    const txBytes = analysisBuckets.value.map((bucket) => Number(bucket.tx_bytes) || 0)
    const compactMaxBytes = Math.max(0, ...rxBytes, ...txBytes)
    const compactUnit = pickUnit(compactMaxBytes)
    const compactTimestamps = analysisBuckets.value.map((bucket) => formatTrafficBucketTime(bucket))
    return buildCompactChartOption(compactTimestamps, rxBytes, txBytes, compactUnit)
  }

  if (props.mode === 'device') {
    return {
      tooltip: {
        trigger: 'axis',
        axisPointer: { type: 'cross', label: { backgroundColor: readThemeColor('--ui-text-muted', '#5B6B7A') } },
        renderMode: 'html',
        formatter: (params: unknown) => {
          const list: TooltipParam[] = Array.isArray(params)
            ? params.filter((item): item is TooltipParam => !!item && typeof item === 'object')
            : []
          const axisLabel = list[0]?.axisValue ?? ''
          const dataIndex = Number(list[0]?.dataIndex ?? -1)
          const timeLabel = formatTrafficTooltipTime(snapshot.periodStarts[dataIndex], axisLabel)
          const point = list[0]
          const value = Number(point?.value) || 0
          return [
            tooltipText('font-bold mb-1', timeLabel),
            tooltipRow(deviceSeriesName.value, `${value.toFixed(unit.decimals)} ${unit.label}`)
          ]
        }
      },
      grid: {
        left: '3%',
        right: '4%',
        bottom: 28,
        top: 24,
        containLabel: true
      },
      xAxis: [
        {
          type: 'category',
          boundaryGap: false,
          data: timestamps,
          axisLine: { lineStyle: { color: readThemeColor('--ui-text-muted', '#5B6B7A') } }
        }
      ],
      yAxis: [
        {
          type: 'value',
          name: t('proxyTraffic.traffic.axisTraffic', { unit: unit.label }),
          splitLine: { lineStyle: { color: readThemeColor('--ui-border', '#E3EAF0'), type: 'dashed', opacity: 0.3 } },
          axisLine: { lineStyle: { color: readThemeColor('--ui-text-muted', '#5B6B7A') } }
        }
      ],
      dataZoom: [
        {
          type: 'inside',
          filterMode: 'none'
        }
      ],
      series: [
        {
          name: deviceSeriesName.value,
          type: 'line',
          symbol: 'none',
          smooth: true,
          areaStyle: { opacity: 0.18 },
          lineStyle: { width: 2.5, opacity: 0.95 },
          emphasis: { focus: 'series' },
          data: totalBytesByTs.map(v => v / unit.divisor)
        }
      ],
      backgroundColor: 'transparent'
    }
  }

  const stackedSeries = devices.map(dev => ({
    name: dev,
    type: 'line',
    stack: 'Total',
    areaStyle: {},
    symbol: 'none',
    smooth: true,
    emphasis: { focus: 'series' },
    data: (series[dev] || []).map(v => Number(v || 0) / unit.divisor)
  }))

  const totalSeriesName = t('proxyTraffic.traffic.totalTraffic')
  const totalSeries = {
    name: totalSeriesName,
    type: 'line',
    symbol: 'none',
    smooth: true,
    lineStyle: { width: 2, opacity: 0.9 },
    emphasis: { focus: 'series' },
    data: totalBytesByTs.map(v => v / unit.divisor)
  }

  return {
    tooltip: {
      trigger: 'axis',
      axisPointer: { type: 'cross', label: { backgroundColor: readThemeColor('--ui-text-muted', '#5B6B7A') } },
      renderMode: 'html',
      formatter: (params: unknown) => {
        const list: TooltipParam[] = Array.isArray(params)
          ? params.filter((item): item is TooltipParam => !!item && typeof item === 'object')
          : []
        const axisLabel = list[0]?.axisValue ?? ''
        const dataIndex = Number(list[0]?.dataIndex ?? -1)
        const timeLabel = formatTrafficTooltipTime(snapshot.periodStarts[dataIndex], axisLabel)
        const totalItem = list.find(item => item?.seriesName === totalSeriesName)
        const deviceItems = list.filter(item => item?.seriesName !== totalSeriesName)
        deviceItems.sort((a, b) => (Number(b?.value) || 0) - (Number(a?.value) || 0))

        const topItems = deviceItems.slice(0, 6)
        const otherItems = deviceItems.slice(6)
        const otherSum = otherItems.reduce((sum, item) => sum + (Number(item?.value) || 0), 0)

        const totalVal = Number(totalItem?.value) || 0
        const valueText = (value: number) => `${value.toFixed(unit.decimals)} ${unit.label}`
        const rows = document.createElement('div')
        rows.className = 'mt-1'
        for (const item of topItems) {
          const row = tooltipRow(`● ${item.seriesName ?? ''}`, valueText(Number(item.value) || 0))
          if (typeof item.color === 'string' && row.firstElementChild instanceof HTMLElement) {
            row.firstElementChild.style.color = item.color
          }
          rows.append(row)
        }
        if (otherItems.length > 0) {
          rows.append(tooltipRow(t('proxyTraffic.traffic.others', { count: otherItems.length }), valueText(otherSum), 'text-[var(--ui-muted)]'))
        }
        return [tooltipText('font-bold mb-1', timeLabel), tooltipRow(totalSeriesName, valueText(totalVal), 'font-bold'), rows]
      }
    },
    legend: {
      type: 'scroll',
      data: [totalSeriesName, ...devices],
      textStyle: { color: readThemeColor('--ui-text-muted', '#5B6B7A') },
      top: 0,
      left: 10,
      right: 10,
      height: 44
    },
    grid: {
      left: '3%',
      right: '4%',
      bottom: 28,
      top: 56,
      containLabel: true
    },
    xAxis: [
      {
        type: 'category',
        boundaryGap: false,
        data: timestamps,
        axisLine: { lineStyle: { color: readThemeColor('--ui-text-muted', '#5B6B7A') } }
      }
    ],
    yAxis: [
      {
        type: 'value',
        name: t('proxyTraffic.traffic.axisTraffic', { unit: unit.label }),
        splitLine: { lineStyle: { color: readThemeColor('--ui-border', '#E3EAF0'), type: 'dashed', opacity: 0.3 } },
        axisLine: { lineStyle: { color: readThemeColor('--ui-text-muted', '#5B6B7A') } }
      }
    ],
    dataZoom: [
      {
        type: 'inside',
        filterMode: 'none'
      }
    ],
    series: [totalSeries, ...stackedSeries],
    // Canvas text does not inherit CSS fonts; use the console font so Korean
    // labels render with the same face instead of a system fallback.
    textStyle: { fontFamily: readFontFamily() },
    backgroundColor: 'transparent'
  }
})

type TrafficUnit = ReturnType<typeof pickUnit>

function buildCompactChartOption(timestamps: string[], rxBytes: number[], txBytes: number[], unit: TrafficUnit) {
  const download = t('proxyTraffic.traffic.download')
  const upload = t('proxyTraffic.traffic.upload')
  const line = (name: string, color: string, values: number[]) => ({
    name,
    type: 'line',
    symbol: 'none',
    smooth: true,
    lineStyle: { width: 2, color },
    emphasis: { focus: 'series' },
    data: values.map((value) => value / unit.divisor)
  })
  return {
    color: [readThemeColor('--ui-communication', '#7E35DB'), readThemeColor('--ui-success', '#1F7A4D')],
    tooltip: { trigger: 'axis' },
    legend: { data: [download, upload], top: 0, right: 8 },
    grid: { left: 12, right: 18, top: 38, bottom: 22, containLabel: true },
    xAxis: [{
      type: 'category',
      boundaryGap: false,
      data: timestamps,
      axisTick: { show: false },
      axisLine: { lineStyle: { color: readThemeColor('--ui-text-muted', '#5B6B7A') } }
    }],
    yAxis: [{
      type: 'value',
      name: t('proxyTraffic.traffic.axisTraffic', { unit: unit.label }),
      splitLine: { lineStyle: { color: readThemeColor('--ui-border', '#E3EAF0'), type: 'dashed', opacity: 0.28 } }
    }],
    dataZoom: [{ type: 'inside', filterMode: 'none' }],
    series: [line(download, readThemeColor('--ui-communication', '#7E35DB'), rxBytes), line(upload, readThemeColor('--ui-success', '#1F7A4D'), txBytes)],
    backgroundColor: 'transparent'
  }
}

watchEffect(() => {
  if (chartOption.value && !VChartComp.value && !chartLoadError.value) {
    void ensureChartLoaded()
  }
})

function retryChartLoad() {
  chartLoadError.value = null
  chartInitPromise = null
  void ensureChartLoaded()
}

function handleRangeChange(value: unknown) {
  if (value === 'day' || value === 'week' || value === 'month') {
    emit('update:range', value)
  }
}
</script>

<template>
  <div :class="panelClass">
    <div class="traffic-panel-header">
      <div class="traffic-panel-heading">
        <span v-if="mode === 'global'" class="traffic-panel-kicker">TRAFFIC ANALYSIS</span>
        <h2>{{ title === undefined ? t('proxyTraffic.traffic.title') : title }}</h2>
        <p>{{ subtitle === undefined ? t('proxyTraffic.traffic.subtitle') : subtitle }}</p>
      </div>
      <div class="traffic-panel-actions">
        <ToggleGroup
          type="single"
          required
          variant="outline"
          class="traffic-period-control"
          :model-value="range"
          :disabled="disabled"
          :aria-label="t('proxyTraffic.traffic.periodAria')"
          @update:model-value="handleRangeChange"
        >
          <ToggleGroupItem value="day" class="traffic-period-item">{{ t('proxyTraffic.traffic.day') }}</ToggleGroupItem>
          <ToggleGroupItem value="week" class="traffic-period-item">{{ t('proxyTraffic.traffic.week') }}</ToggleGroupItem>
          <ToggleGroupItem value="month" class="traffic-period-item">{{ t('proxyTraffic.traffic.month') }}</ToggleGroupItem>
        </ToggleGroup>
        <RefreshButton :loading="loading" :disabled="disabled" @click="emit('refresh')" />
        <Button
          v-if="!compact"
          variant="outline"
          :aria-expanded="detailsVisible"
          @click="detailsVisible = !detailsVisible"
        >
          {{ detailsVisible ? t('proxyTraffic.traffic.hideDetails') : t('proxyTraffic.traffic.showDetails') }}
        </Button>
      </div>
    </div>

    <div v-if="disabled" class="ui-panel-muted p-6 text-sm text-[var(--ui-muted)]">
      {{ t('proxyTraffic.traffic.networkDisabled') }}
    </div>

    <template v-else>
      <ErrorState
        v-if="error"
        class="mb-4"
        :title="t('proxyTraffic.traffic.loadFailed')"
        :message="error.message"
        :status-code="error.status"
        :request-method="error.method"
        :request-url="error.url"
        :last-success-at="lastOkAt"
        :retry-text="t('common.retry')"
        @retry="emit('refresh')"
      />

      <div v-if="!compact" class="traffic-metrics" :aria-label="t('proxyTraffic.traffic.summaryAria')">
        <div class="traffic-metric is-download">
          <span>{{ t('proxyTraffic.traffic.rangeDownload', { range: rangeText }) }}</span>
          <strong>{{ formatBytes(analysisTotal.rx) }}</strong>
        </div>
        <div class="traffic-metric is-upload">
          <span>{{ t('proxyTraffic.traffic.rangeUpload', { range: rangeText }) }}</span>
          <strong>{{ formatBytes(analysisTotal.tx) }}</strong>
        </div>
        <div class="traffic-metric is-total">
          <span>{{ t('proxyTraffic.traffic.rangeTotal', { range: rangeText }) }}</span>
          <strong>{{ formatBytes(analysisTotal.total) }}</strong>
        </div>
      </div>

      <div v-if="chartOption && VChartComp" :class="compact ? 'compact-chart' : 'traffic-chart'">
        <component :is="VChartComp" class="chart" :option="chartOption" autoresize />
      </div>
      <ErrorState
        v-else-if="chartOption && chartLoadError"
        class="mb-6"
        :title="t('proxyTraffic.traffic.chartFailed')"
        :message="chartLoadError"
        :retry-text="t('proxyTraffic.traffic.retryChart')"
        @retry="retryChartLoad"
      />
      <div
        v-else-if="chartOption && chartLoading"
        class="traffic-chart-placeholder ui-panel-muted border border-dashed border-[var(--ui-border)]"
      >
        {{ t('proxyTraffic.traffic.chartLoading') }}
      </div>
      <div
        v-else
        class="traffic-chart-placeholder ui-panel-muted border border-dashed border-[var(--ui-border)]"
      >
        {{ t('proxyTraffic.traffic.noChartData') }}
      </div>

      <footer v-if="compact" class="traffic-summary">
        <span>{{ t('proxyTraffic.traffic.download') }} <strong class="download-value">{{ formatBytes(analysisTotal.rx) }}</strong></span>
        <span>{{ t('proxyTraffic.traffic.upload') }} <strong class="upload-value">{{ formatBytes(analysisTotal.tx) }}</strong></span>
        <span>{{ t('proxyTraffic.traffic.totalTraffic') }} <strong>{{ formatBytes(analysisTotal.total) }}</strong></span>
      </footer>

      <section v-else-if="detailsVisible" class="traffic-detail" :aria-label="t('proxyTraffic.traffic.detailAria')">
        <header>
          <div>
            <strong>{{ t('proxyTraffic.traffic.periodDetails') }}</strong>
            <span>{{ t('proxyTraffic.traffic.fromSamples') }}</span>
          </div>
          <span>{{ t('proxyTraffic.traffic.recordCount', { count: analysisBuckets.length }) }}</span>
        </header>
        <div class="traffic-detail-table relative min-h-24">
          <LoadingOverlay :show="!!loading" />
          <Table class="text-xs">
            <TableHeader>
              <TableRow>
                <TableHead class="h-8 min-w-[140px]">{{ t('proxyTraffic.traffic.time') }}</TableHead>
                <TableHead class="h-8 min-w-[120px]">{{ t('proxyTraffic.traffic.download') }}</TableHead>
                <TableHead class="h-8 min-w-[120px]">{{ t('proxyTraffic.traffic.upload') }}</TableHead>
                <TableHead class="h-8 min-w-[120px]">{{ t('proxyTraffic.traffic.total') }}</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              <TableRow
                v-for="(row, index) in analysisBuckets"
                :key="`${index}-${row.bucket}`"
                class="even:bg-muted/40"
              >
                <TableCell class="py-1">{{ formatTrafficBucketTime(row || {}) }}</TableCell>
                <TableCell class="py-1">{{ formatBytes(row?.rx_bytes) }}</TableCell>
                <TableCell class="py-1">{{ formatBytes(row?.tx_bytes) }}</TableCell>
                <TableCell class="py-1">{{ formatBytes(row?.total_bytes) }}</TableCell>
              </TableRow>
              <TableEmpty v-if="!analysisBuckets.length" :colspan="4" />
            </TableBody>
          </Table>
        </div>
      </section>
    </template>
  </div>
</template>

<style scoped>
.traffic-panel-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
}

.traffic-analysis-panel {
  padding: 30px;
  border-radius: var(--ui-radius-xl);
  background: linear-gradient(155deg, color-mix(in srgb, var(--ui-surface) 98%, var(--ui-primary) 2%), var(--ui-surface));
}

.traffic-panel-heading { min-width: 0; }
.traffic-panel-kicker { display: block; margin-bottom: 6px; color: var(--ui-primary); font: 700 var(--ui-font-caption) ui-monospace, SFMono-Regular, Menlo, monospace; letter-spacing: .14em; }
.traffic-panel-heading h2 { margin: 0; color: var(--ui-text); font-size: 22px; font-weight: 650; line-height: 1.25; }
.traffic-panel-heading p { margin: 4px 0 0; color: var(--ui-text-muted); font-size: 13px; }

.traffic-metrics {
  margin: 26px 0 18px;
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  border-block: 1px solid var(--ui-border);
}

.traffic-metric { min-width: 0; padding: 18px 20px; }
.traffic-metric + .traffic-metric { border-left: 1px solid var(--ui-border); }
.traffic-metric span { display: block; color: var(--ui-text-muted); font-size: 12px; }
.traffic-metric strong { display: block; margin-top: 5px; color: var(--ui-text); font: 700 20px ui-monospace, SFMono-Regular, Menlo, monospace; overflow-wrap: anywhere; }
.traffic-metric.is-download strong { color: var(--ui-communication); }
.traffic-metric.is-upload strong { color: var(--ui-success); }
.traffic-metric.is-total strong { color: var(--ui-primary); }

.traffic-chart {
  width: 100%;
  height: 235px;
}

.traffic-panel-actions {
  flex: 0 0 auto;
  display: flex;
  align-items: center;
  gap: 8px;
}

.traffic-period-control { flex: 0 0 auto; }
.traffic-period-item { min-width: 48px; min-height: 38px; }

.compact-chart {
  width: 100%;
  height: 260px;
}

.traffic-chart-placeholder {
  height: 235px;
  margin-bottom: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: var(--ui-radius-lg);
  color: var(--ui-text-muted);
  font-size: 13px;
}

.traffic-detail { min-width: 0; overflow: hidden; border-top: 1px solid var(--ui-border); }
.traffic-detail > header { min-height: 52px; display: flex; align-items: center; justify-content: space-between; gap: 16px; color: var(--ui-text-muted); font-size: 12px; }
.traffic-detail > header > div { min-width: 0; display: flex; align-items: baseline; gap: 9px; }
.traffic-detail > header strong { color: var(--ui-text); font-size: 13px; }
.traffic-detail-table { width: 100%; min-width: 0; }

.traffic-summary {
  min-height: 42px;
  margin: 0 -24px -24px;
  padding: 0 24px;
  display: flex;
  align-items: center;
  gap: 32px;
  border-top: 1px solid var(--ui-border);
  color: var(--ui-text-muted);
  font-size: 12px;
}

.traffic-summary strong {
  margin-left: 6px;
  color: var(--ui-text);
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
}

.traffic-summary .download-value { color: var(--ui-communication); }
.traffic-summary .upload-value { color: var(--ui-success); }

@media (max-width: 639px) {
  .traffic-analysis-panel { padding: 20px; }

  .traffic-panel-header {
    align-items: stretch;
    flex-direction: column;
  }

  .traffic-panel-actions {
    justify-content: space-between;
  }

  .traffic-period-item { min-width: 46px; min-height: 44px; padding-inline: 12px; }

  .traffic-metrics { margin-top: 22px; grid-template-columns: 1fr; }
  .traffic-metric { padding: 14px 4px; }
  .traffic-metric + .traffic-metric { border-left: 0; border-top: 1px solid var(--ui-border); }

  .traffic-chart { height: 220px; }

  .traffic-detail > header > div { align-items: flex-start; flex-direction: column; gap: 1px; }

  .compact-chart {
    height: 220px;
  }

  .traffic-summary {
    padding: 10px 24px;
    align-items: flex-start;
    flex-direction: column;
    gap: 5px;
  }
}
</style>
