<script setup lang="ts">
import { t } from '../../i18n'
import { computed } from 'vue'
import CommandComposer from './CommandComposer.vue'
import CommandTimeline from './CommandTimeline.vue'
import type { DeviceMgmtListItem } from '../../types/api'
import type { BalanceQuery, CommandDefinition, CommandEvent } from '../../types/commands'
import { commandTargetDevice } from '../../utils/commandInput'
import { CircleAlertIcon, HistoryIcon, RefreshCwIcon, SmartphoneIcon, Trash2Icon, WalletIcon } from '@lucide/vue'
import { formatDeviceTime } from '../../utils/deviceTime'
import { Button } from '../ui/button'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '../ui/select'
import { Tooltip, TooltipContent, TooltipTrigger } from '../ui/tooltip'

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

      <div class="device-target">
        <label for="command-target-device" class="device-label">{{ t('commandCenter.chat.targetDevice') }}</label>
        <Select
          :model-value="selectedDevice"
          @update:model-value="emit('update:selectedDevice', String($event || ''))"
        >
          <SelectTrigger id="command-target-device" class="device-select" :aria-label="t('commandCenter.chat.targetAria')">
            <SmartphoneIcon class="size-4" aria-hidden="true" />
            <SelectValue class="flex-1 text-left" :placeholder="t('commandCenter.chat.selectDevice')" />
          </SelectTrigger>
          <SelectContent>
            <SelectItem v-for="device in devices" :key="device.id" :value="device.id">{{ device.name || device.id }}</SelectItem>
          </SelectContent>
        </Select>
      </div>

      <div class="chat-actions">
        <Tooltip>
          <TooltipTrigger as-child>
            <Button
              variant="outline"
              :loading="refreshing"
              :disabled="refreshing"
              :aria-label="t('commandCenter.chat.refreshTooltip')"
              @click="emit('refresh')"
            >
              <RefreshCwIcon v-if="!refreshing" class="size-4" /><span class="action-text">{{ t('common.refresh') }}</span>
            </Button>
          </TooltipTrigger>
          <TooltipContent side="bottom">{{ t('commandCenter.chat.refreshTooltip') }}</TooltipContent>
        </Tooltip>
        <Tooltip>
          <TooltipTrigger as-child>
            <Button variant="outline" :aria-label="t('commandCenter.chat.balanceTooltip')" @click="emit('openBalance')">
              <WalletIcon class="size-4" /><span class="action-text">{{ t('commandCenter.chat.balanceHistory') }}</span>
            </Button>
          </TooltipTrigger>
          <TooltipContent side="bottom">{{ t('commandCenter.chat.balanceTooltip') }}</TooltipContent>
        </Tooltip>
        <Tooltip v-if="hasOlder">
          <TooltipTrigger as-child>
            <Button variant="outline" :loading="loadingOlder" :aria-label="t('commandCenter.chat.olderTooltip')" @click="emit('loadOlder')">
              <HistoryIcon v-if="!loadingOlder" class="size-4" /><span class="action-text">{{ t('commandCenter.chat.older') }}</span>
            </Button>
          </TooltipTrigger>
          <TooltipContent side="bottom">{{ t('commandCenter.chat.olderTooltip') }}</TooltipContent>
        </Tooltip>
        <Tooltip>
          <TooltipTrigger as-child>
            <Button variant="outline" :aria-label="t('commandCenter.chat.clearAria')" @click="emit('clearHistory')">
              <Trash2Icon class="size-4" /><span class="action-text">{{ t('commandCenter.chat.clearHistory') }}</span>
            </Button>
          </TooltipTrigger>
          <TooltipContent side="bottom">{{ t('commandCenter.chat.clearTooltip') }}</TooltipContent>
        </Tooltip>
      </div>

      <p v-if="syncWarning" class="sync-warning" role="status">
        <CircleAlertIcon class="warning-icon size-4" aria-hidden="true" />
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
.chat-shell { min-width: 0; min-height: 0; height: 100%; display: grid; grid-template-columns: minmax(0, 1fr); grid-template-rows: auto minmax(0, 1fr) auto; }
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
.chat-actions > button { min-height: 36px; gap: 5px; }
.device-target { flex: 0 1 180px; min-width: 0; display: grid; gap: 2px; }
.device-label { color: var(--ui-muted); font-size: var(--ui-font-caption); }
.device-select { width: 100%; min-height: 36px; }
.sync-warning { flex-basis: 100%; margin: 0; display: flex; align-items: baseline; gap: 6px; color: var(--ui-danger); font-size: var(--ui-font-body-sm); overflow-wrap: anywhere; }
.sync-warning .warning-icon { flex-shrink: 0; align-self: center; }
.command-history { min-width: 0; min-height: 0; display: grid; grid-template-rows: auto minmax(0, 1fr); }
.command-history > h3 { margin: 0; padding: 10px 12px 6px; color: var(--ui-text); font-size: var(--ui-font-title); font-weight: var(--ui-font-weight-title); }

@media (max-width: 680px) {
  .chat-header { align-items: start; }
  .chat-heading { flex-basis: 100%; }
  .device-target { flex: 1 1 180px; }
  .chat-actions > button { min-height: 44px; min-width: 44px; padding-inline: 6px; }
  .chat-actions .action-text { display: none; }
  .device-select { min-height: 44px; }
}
</style>
