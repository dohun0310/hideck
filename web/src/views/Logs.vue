<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted, nextTick, watch } from 'vue'
import { storeToRefs } from 'pinia'
import { DownloadIcon, PauseIcon, PlayIcon, Trash2Icon } from '@lucide/vue'
import { Button } from '../components/ui/button'
import { Checkbox } from '../components/ui/checkbox'
import { InputGroup, InputGroupInput } from '../components/ui/input-group'
import { Label } from '../components/ui/label'
import { message } from '../components/ui/message'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '../components/ui/select'
import { useLogsStore } from '../stores/logs'
import { useEventStream } from '../composables/useEventStream'
import { t } from '../i18n'
import { deviceNow, formatDeviceDate, formatDeviceDateTime } from '../utils/deviceTime'

// 日志条目类型
interface LogEntry {
  time: string
  level: string
  caller: string
  message: string
  fields?: string
}

const logsStore = useLogsStore()
const { logs } = storeToRefs(logsStore)

const connected = ref(false)
const paused = ref(false)
const autoScroll = ref(true)
type LevelFilter = 'all' | 'debug' | 'info' | 'warn' | 'error'
const levelFilter = ref<LevelFilter>('all')
const levelOptions: Array<{ label: string; value: Exclude<LevelFilter, 'all'> }> = [
  { label: 'DEBUG', value: 'debug' },
  { label: 'INFO', value: 'info' },
  { label: 'WARN', value: 'warn' },
  { label: 'ERROR', value: 'error' }
]
const searchQuery = ref('')
const maxLogs = 1000
const lastConnectError = ref<string>('')

// 日志容器引用
const logContainer = ref<HTMLElement | null>(null)

// 过滤后的日志
const filteredLogs = computed(() => {
  let result = logs.value

  // 级别过滤（精确匹配选中的级别）
  if (levelFilter.value !== 'all') {
    result = result.filter(log => 
      log.level.toLowerCase() === levelFilter.value.toLowerCase()
    )
  }

  // 搜索过滤
  if (searchQuery.value.trim()) {
    const q = searchQuery.value.toLowerCase()
    result = result.filter(log =>
      log.message.toLowerCase().includes(q) ||
      log.caller.toLowerCase().includes(q) ||
      (log.fields && log.fields.toLowerCase().includes(q))
    )
  }

  return result
})

const stream = useEventStream<LogEntry>({
  path: '/logs/stream',
  eventName: 'log',
  query: { level: '' },
  parse: (payload) => JSON.parse(payload) as LogEntry,
  onConnected: () => {
    connected.value = true
    lastConnectError.value = ''
  },
  onEvent: (entry) => {
    if (paused.value) return
    logsStore.append(entry, maxLogs)
    if (!autoScroll.value) return
    nextTick(() => {
      if (logContainer.value) logContainer.value.scrollTop = logContainer.value.scrollHeight
    })
  }
})

function connect() {
  connected.value = false
  stream.setPaused(false)
}

function disconnect() {
  stream.disconnect()
  connected.value = false
}

// 暂停/继续
function togglePause() {
  paused.value = !paused.value
  stream.setPaused(paused.value)
  if (!paused.value) connect()
}

// 清空日志
function clearLogs() {
  logsStore.clear()
}

// 导出日志
function exportLogs() {
  const content = filteredLogs.value.map(log => {
    const time = formatDeviceDateTime(log.time, { fallback: log.time })
    const fields = log.fields ? ` ${log.fields}` : ''
    return `[${time}] ${log.level.toUpperCase().padEnd(5)} ${log.caller} ${log.message}${fields}`
  }).join('\n')

  const blob = new Blob([content], { type: 'text/plain' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = `logs-${formatDeviceDate(deviceNow())}.txt`
  a.click()
  URL.revokeObjectURL(url)
  message.success(t('messaging.logs.exported'))
}

// 日志级别颜色
function getLevelClass(level: string): string {
  switch (level.toLowerCase()) {
    case 'debug': return 'log-level-debug'
    case 'info': return 'log-level-info'
    case 'warn': return 'log-level-warn'
    case 'error': return 'log-level-error'
    case 'fatal': return 'log-level-fatal'
    default: return 'log-level-debug'
  }
}

// 格式化日期时间
function formatDateTime(isoTime: string): string {
  return formatDeviceDateTime(isoTime, { fallback: isoTime })
}

// 加载历史日志
async function loadHistory() {
  const result = await logsStore.fetchHistory(500)
  if (!result.ok) return
  nextTick(() => {
    if (logContainer.value) logContainer.value.scrollTop = logContainer.value.scrollHeight
  })
}

onMounted(async () => {
  await loadHistory()
  connect()
})

onUnmounted(() => {
  disconnect()
})

watch(levelFilter, () => {
  stream.setQuery({ level: levelFilter.value === 'all' ? '' : levelFilter.value })
  if (!paused.value) {
    connect()
  }
})
</script>

<template>
  <div class="app-page logs-page">
    <section class="logs-workspace" aria-labelledby="logs-output-title">
      <header class="logs-toolbar">
        <div class="logs-toolbar-top">
          <div>
            <h1 id="logs-output-title">{{ t('messaging.logs.runtimeOutput') }}</h1>
            <p class="logs-meta">
              <span class="logs-status" :class="{ 'is-live': connected }" role="status">
                {{ t(connected ? 'messaging.logs.live' : 'messaging.logs.disconnected') }}
              </span>
              <span>{{ t('messaging.logs.showing', { shown: filteredLogs.length, total: logs.length }) }}</span>
            </p>
          </div>
          <div class="logs-actions">
            <Button variant="outline" class="max-[740px]:h-11" @click="togglePause">
              <component :is="paused ? PlayIcon : PauseIcon" aria-hidden="true" />
              {{ t(paused ? 'messaging.logs.resume' : 'messaging.logs.pause') }}
            </Button>
            <Button variant="outline" class="max-[740px]:h-11" @click="exportLogs">
              <DownloadIcon aria-hidden="true" />
              {{ t('messaging.logs.export') }}
            </Button>
            <Button variant="outline" class="max-[740px]:h-11" @click="clearLogs">
              <Trash2Icon aria-hidden="true" />
              {{ t('messaging.logs.clear') }}
            </Button>
          </div>
        </div>
        <div class="logs-filters">
          <Select v-model="levelFilter">
            <SelectTrigger :aria-label="t('messaging.logs.level')" class="w-full">
              <SelectValue :placeholder="t('messaging.logs.level')" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="all">{{ t('common.all') }}</SelectItem>
              <SelectItem v-for="option in levelOptions" :key="option.value" :value="option.value">{{ option.label }}</SelectItem>
            </SelectContent>
          </Select>
          <InputGroup>
            <InputGroupInput
              v-model="searchQuery"
              :aria-label="t('messaging.logs.searchPlaceholder')"
              :placeholder="t('messaging.logs.searchPlaceholder')"
              clearable
            />
          </InputGroup>
          <div class="logs-autoscroll">
            <Checkbox id="logs-auto-scroll" v-model="autoScroll" />
            <Label for="logs-auto-scroll" class="font-normal">{{ t('messaging.logs.autoScroll') }}</Label>
          </div>
        </div>
        <p v-if="!connected && lastConnectError" class="logs-error" role="status">{{ lastConnectError }}</p>
      </header>

      <div ref="logContainer" class="log-console" role="region" aria-labelledby="logs-output-title" tabindex="0">
        <p v-if="filteredLogs.length === 0" class="log-empty">
          {{ t(connected ? 'messaging.logs.waiting' : 'messaging.logs.notConnected') }}
        </p>
        <div v-for="(log, idx) in filteredLogs" :key="idx" class="log-row">
          <time class="log-time">{{ formatDateTime(log.time) }}</time>
          <strong :class="getLevelClass(log.level)">{{ log.level.toUpperCase() }}</strong>
          <span class="log-caller">{{ log.caller }}</span>
          <div class="log-detail">
            <div class="log-message">{{ log.message }}</div>
            <div v-if="log.fields" class="log-fields">{{ log.fields }}</div>
          </div>
        </div>
      </div>
    </section>
  </div>
</template>

<style scoped>
.logs-workspace {
  min-width: 0;
  display: grid;
  grid-template-rows: auto minmax(18rem, 1fr);
  min-height: 32rem;
  height: calc(100dvh - 112px);
}
.logs-toolbar { padding-block-end: 12px; display: grid; gap: 8px; }
.logs-toolbar-top, .logs-meta, .logs-actions { display: flex; align-items: center; flex-wrap: wrap; gap: 6px 12px; }
.logs-toolbar-top { justify-content: space-between; }
.logs-toolbar h1 { margin: 0; color: var(--ui-text); font-size: var(--ui-font-section); font-weight: var(--ui-font-weight-title); }
.logs-meta { margin: 4px 0 0; color: var(--ui-muted); font-size: var(--ui-font-body-sm); }
.logs-status { color: var(--ui-warning); }
.logs-status.is-live { color: var(--ui-success); }
.logs-actions { gap: 6px; }
.logs-error { margin: 0; color: var(--ui-danger); font-size: var(--ui-font-body-sm); overflow-wrap: anywhere; }
.logs-filters { display: grid; grid-template-columns: minmax(100px, 140px) minmax(0, 1fr) auto; align-items: center; gap: 6px 12px; }
.logs-autoscroll { display: flex; align-items: center; gap: 8px; color: var(--ui-text); }
.log-console {
  min-width: 0;
  overflow: auto;
  border: 1px solid var(--ui-border);
  background: var(--ui-surface);
  color: var(--ui-text);
  font: var(--ui-font-body-sm)/1.6 ui-monospace, SFMono-Regular, Menlo, monospace;
  font-variant-numeric: tabular-nums;
  scrollbar-gutter: stable;
}
.log-console:focus-visible { outline: 2px solid var(--ui-primary); outline-offset: -2px; }
.log-empty { margin: 0; padding: 24px 12px; }
.log-row {
  display: grid;
  grid-template-columns: minmax(10ch, 22ch) minmax(5ch, auto) minmax(0, 22ch) minmax(0, 1fr);
  align-items: baseline;
  gap: 2px 12px;
  padding: 7px 12px;
  border-bottom: 1px solid var(--ui-border-muted);
}
.log-empty, .log-time, .log-caller, .log-fields, .log-level-debug { color: var(--ui-muted); }
.log-caller, .log-time { overflow-wrap: anywhere; }
.log-message, .log-fields { white-space: pre-wrap; overflow-wrap: anywhere; }
.log-level-info { color: var(--ui-info); }
.log-level-warn { color: var(--ui-warning); }
.log-level-error, .log-level-fatal { color: var(--ui-danger); }

@media (max-width: 740px) {
  .logs-workspace { height: auto; grid-template-rows: auto minmax(20rem, 60dvh); }
  .log-row { grid-template-columns: auto minmax(5ch, 1fr); }
  .log-caller, .log-detail { grid-column: 1 / -1; }
  .logs-autoscroll { min-height: 44px; }
}
@media (max-width: 460px) {
  .logs-filters { grid-template-columns: minmax(90px, 1fr) minmax(0, 2fr); }
  .logs-autoscroll { grid-column: 1 / -1; }
}
</style>
