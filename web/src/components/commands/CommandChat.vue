<script setup lang="ts">
import { t } from '../../i18n'
import { computed } from 'vue'
import CommandComposer from './CommandComposer.vue'
import CommandTimeline from './CommandTimeline.vue'
import type { DeviceMgmtListItem } from '../../types/api'
import type { BalanceQuery, CommandDefinition, CommandEvent } from '../../types/commands'
import { commandTargetDevice } from '../../utils/commandInput'
import {
  Delete24Regular,
  History24Regular,
  Phone24Regular,
  ArrowSync24Regular,
  ErrorCircle24Regular,
  Wallet24Regular
} from '@vicons/fluent'
import { formatDeviceTime } from '../../utils/deviceTime'

const props = defineProps<{
  events: CommandEvent[]
  balanceQueries: BalanceQuery[]
  definitions: CommandDefinition[]
  devices: DeviceMgmtListItem[]
  selectedDevice: string
  loading: boolean
  loadingOlder: boolean
  hasOlder: boolean
  historyVersion: number
  refreshVersion: number
  busy: boolean
  streamConnected: boolean
  streamStarted: boolean
  refreshing: boolean
  syncWarning: string
  lastSyncedAt: number | null
}>()

const visibleEvents = computed(() => props.events.filter((event) => {
  if (!props.selectedDevice) return true
  const target = commandTargetDevice(event.execution?.input || '', props.definitions)
  return target === null || target === props.selectedDevice
}))

const visibleBalanceQueries = computed(() => props.balanceQueries.filter((query) => (
  !props.selectedDevice || query.device_id === props.selectedDevice
)))
const deviceIds = computed(() => props.devices.map((device) => device.id))
const visibleRecordCount = computed(() => visibleEvents.value.length + visibleBalanceQueries.value.length)
const syncLabel = computed(() => props.lastSyncedAt
  ? t('commandCenter.chat.syncedAt', { time: formatDeviceTime(props.lastSyncedAt, { clientClock: true, fallback: '--:--:--' }) })
  : t('commandCenter.chat.awaitingSync')
)

const emit = defineEmits<{
  'update:selectedDevice': [value: string]
  loadOlder: []
  clearHistory: []
  openBalance: []
  refresh: []
  submit: [input: string]
  dangerous: [command: CommandDefinition]
}>()
</script>

<template>
  <section class="chat-shell" :aria-label="t('commandCenter.chat.title')">
    <header class="chat-header">
      <div class="chat-heading">
        <div>
          <div class="chat-title-row">
            <h1>{{ t('commandCenter.chat.title') }}</h1>
            <span class="stream-state" :class="{ online: streamConnected }" aria-live="polite">
              {{ streamConnected ? t('commandCenter.chat.streamLive') : streamStarted ? t('commandCenter.chat.streamReconnecting') : t('commandCenter.chat.streamPaused') }}
            </span>
          </div>
          <span class="record-count">{{ t('commandCenter.chat.recordSummary', { count: visibleRecordCount, sync: syncLabel }) }}</span>
        </div>
      </div>

      <label class="device-target">
        <span class="device-label">{{ t('commandCenter.chat.targetDevice') }}</span>
        <el-select
          :model-value="selectedDevice"
          :placeholder="t('commandCenter.chat.selectDevice')"
          :aria-label="t('commandCenter.chat.targetAria')"
          @update:model-value="emit('update:selectedDevice', String($event || ''))"
        >
          <template #prefix><el-icon><Phone24Regular /></el-icon></template>
          <el-option v-for="device in devices" :key="device.id" :label="device.name || device.id" :value="device.id" />
        </el-select>
      </label>

      <div class="chat-actions">
        <el-tooltip :content="t('commandCenter.chat.refreshTooltip')" placement="bottom">
          <el-button
            :loading="refreshing"
            :disabled="refreshing"
            :aria-label="t('commandCenter.chat.refreshTooltip')"
            @click="emit('refresh')"
          >
            <el-icon><ArrowSync24Regular /></el-icon><span>{{ t('common.refresh') }}</span>
          </el-button>
        </el-tooltip>
        <el-tooltip :content="t('commandCenter.chat.balanceTooltip')" placement="bottom">
          <el-button :aria-label="t('commandCenter.chat.balanceTooltip')" @click="emit('openBalance')">
            <el-icon><Wallet24Regular /></el-icon><span>{{ t('commandCenter.chat.balanceHistory') }}</span>
          </el-button>
        </el-tooltip>
        <el-tooltip v-if="hasOlder" :content="t('commandCenter.chat.olderTooltip')" placement="bottom">
          <el-button :loading="loadingOlder" :aria-label="t('commandCenter.chat.olderTooltip')" @click="emit('loadOlder')">
            <el-icon><History24Regular /></el-icon><span>{{ t('commandCenter.chat.older') }}</span>
          </el-button>
        </el-tooltip>
        <el-tooltip :content="t('commandCenter.chat.clearTooltip')" placement="bottom">
          <el-button :aria-label="t('commandCenter.chat.clearAria')" @click="emit('clearHistory')">
            <el-icon><Delete24Regular /></el-icon><span>{{ t('commandCenter.chat.clearHistory') }}</span>
          </el-button>
        </el-tooltip>
      </div>

      <p v-if="syncWarning" class="sync-warning" role="status">
        <el-icon aria-hidden="true"><ErrorCircle24Regular /></el-icon>
        <span>{{ syncWarning }}</span>
      </p>
    </header>

    <section class="command-history" aria-labelledby="command-history-title">
      <h3 id="command-history-title">{{ t('commandCenter.timeline.aria') }}</h3>
      <CommandTimeline
        :events="visibleEvents"
        :balance-queries="visibleBalanceQueries"
        :loading="loading"
        :context-key="`${selectedDevice}:${refreshVersion}`"
        :history-version="historyVersion"
      />
    </section>
    <CommandComposer
        :definitions="definitions"
        :busy="busy"
        :selected-device="selectedDevice"
        :device-ids="deviceIds"
        @submit="emit('submit', $event)"
        @dangerous="emit('dangerous', $event)"
      />
  </section>
</template>

<style scoped>
.chat-shell { min-width: 0; min-height: 0; height: 100%; display: grid; grid-template-rows: auto minmax(0, 1fr) auto; }
.chat-header {
  display: flex;
  flex-wrap: wrap;
  align-items: end;
  gap: 8px 12px;
  padding: 12px;
  border-bottom: 1px solid var(--ui-border);
}
.chat-heading { flex: 1 1 190px; min-width: 0; }
.chat-title-row { display: flex; flex-wrap: wrap; align-items: baseline; gap: 2px 8px; }
.chat-title-row h1 { margin: 0; color: var(--ui-text); font-size: var(--ui-font-section); font-weight: var(--ui-font-weight-title); }
.stream-state { color: var(--ui-warning); font-size: var(--ui-font-caption); }
.stream-state.online { color: var(--ui-success); }
.record-count { color: var(--ui-muted); font-size: var(--ui-font-caption); }
.chat-actions { display: flex; flex-wrap: wrap; align-items: center; gap: 6px; }
.chat-actions :deep(.el-button) { min-height: 36px; margin: 0; }
.chat-actions :deep(.el-button span) { display: inline-flex; align-items: center; gap: 5px; }
.device-target { flex: 0 1 180px; min-width: 0; display: grid; gap: 2px; }
.device-label { color: var(--ui-muted); font-size: var(--ui-font-caption); }
.device-target :deep(.el-select__wrapper) { min-height: 36px; }
.sync-warning { flex-basis: 100%; margin: 0; display: flex; align-items: baseline; gap: 6px; color: var(--ui-danger); font-size: var(--ui-font-body-sm); overflow-wrap: anywhere; }
.sync-warning .el-icon { flex-shrink: 0; }
.command-history { min-width: 0; min-height: 0; display: grid; grid-template-rows: auto minmax(0, 1fr); }
.command-history > h3 { margin: 0; padding: 10px 12px 6px; color: var(--ui-text); font-size: var(--ui-font-title); font-weight: var(--ui-font-weight-title); }

@media (max-width: 680px) {
  .chat-header { align-items: start; }
  .chat-heading { flex-basis: 100%; }
  .device-target { flex: 1 1 180px; }
  .chat-actions :deep(.el-button) { min-height: 44px; min-width: 44px; padding-inline: 6px; }
  .chat-actions :deep(.el-button span span) { display: none; }
  .device-target :deep(.el-select__wrapper) { min-height: 44px; }
}
</style>
