<script setup lang="ts">
import { t } from '../../i18n'
import { computed, nextTick, onMounted, ref, watch } from 'vue'
import BalanceMessage from './BalanceMessage.vue'
import CommandAudioPlayer from './CommandAudioPlayer.vue'
import type { BalanceQuery, CommandEvent } from '../../types/commands'
import { formatDeviceDateTime } from '../../utils/deviceTime'
import { countAddedTimelineRecords, isNearTimelineEnd } from '../../utils/timelineFollow'
import {
  commandSourceLabel,
  presentBalanceState,
  presentCommandEvent,
  type BalanceStatePresentation,
  type CommandEventPresentation
} from '../../utils/commandPresentation'
import {
  Bot24Regular,
  Chat24Regular,
  CheckmarkCircle24Regular,
  Clock24Regular,
  Edit24Regular,
  ErrorCircle24Regular,
  Send24Regular
} from '@vicons/fluent'

const props = defineProps<{
  events: CommandEvent[]
  balanceQueries: BalanceQuery[]
  loading: boolean
  contextKey: string
  historyVersion: number
}>()

type TimelineAnchor = Readonly<{ key: string; offset: number }>

const timelineScroll = ref<HTMLElement | null>(null)
const followingLatest = ref(true)
const pendingRecordCount = ref(0)
let previousScrollTop = 0

type TimelineItem =
  | {
    key: string
    kind: 'command'
    createdAt: string
    event: CommandEvent
    presentation: CommandEventPresentation
  }
  | {
    key: string
    kind: 'balance'
    createdAt: string
    query: BalanceQuery
    presentation: BalanceStatePresentation
  }

const timelineItems = computed<TimelineItem[]>(() => {
  const commands: TimelineItem[] = props.events.map((event) => ({
    key: `command-${event.id}`,
    kind: 'command',
    createdAt: event.created_at,
    event,
    presentation: presentCommandEvent(event)
  }))
  const balances: TimelineItem[] = props.balanceQueries.map((query) => ({
    key: `balance-${query.id}`,
    kind: 'balance',
    createdAt: query.updated_at,
    query,
    presentation: presentBalanceState(query)
  }))
  return [...commands, ...balances].sort((left, right) => (
    Date.parse(left.createdAt) - Date.parse(right.createdAt)
  ))
})

const timelineKeys = computed(() => timelineItems.value.map((item) => item.key))

onMounted(async () => {
  await nextTick()
  scrollToLatest('auto')
})

watch(
  [timelineKeys, () => props.contextKey, () => props.historyVersion],
  async ([nextKeys, nextContext, nextHistory], [previousKeys, previousContext, previousHistory]) => {
    const container = timelineScroll.value
    if (!container) return

    const contextChanged = nextContext !== previousContext
    const historyPrepended = nextHistory !== previousHistory
    const anchor = historyPrepended ? captureVisibleAnchor(container) : null
    const addedCount = countAddedTimelineRecords(previousKeys, nextKeys)

    await nextTick()
    if (contextChanged) {
      scrollToLatest('auto')
      return
    }
    if (historyPrepended) {
      restoreVisibleAnchor(container, anchor)
      return
    }
    if (!previousKeys.length && nextKeys.length) {
      scrollToLatest('auto')
      return
    }
    if (!addedCount) return
    if (followingLatest.value) {
      scrollToLatest(preferredScrollBehavior())
      return
    }
    pendingRecordCount.value += addedCount
  },
  { flush: 'pre' }
)

function captureVisibleAnchor(container: HTMLElement): TimelineAnchor | null {
  const containerTop = container.getBoundingClientRect().top
  const elements = container.querySelectorAll<HTMLElement>('[data-timeline-key]')
  for (const element of elements) {
    const bounds = element.getBoundingClientRect()
    if (bounds.bottom <= containerTop) continue
    return { key: element.dataset.timelineKey || '', offset: bounds.top - containerTop }
  }
  return null
}

function restoreVisibleAnchor(container: HTMLElement, anchor: TimelineAnchor | null) {
  if (!anchor?.key) return
  const element = [...container.querySelectorAll<HTMLElement>('[data-timeline-key]')]
    .find((candidate) => candidate.dataset.timelineKey === anchor.key)
  if (!element) return
  const nextOffset = element.getBoundingClientRect().top - container.getBoundingClientRect().top
  container.scrollTop += nextOffset - anchor.offset
  previousScrollTop = container.scrollTop
}

function preferredScrollBehavior(): ScrollBehavior {
  return window.matchMedia('(prefers-reduced-motion: reduce)').matches ? 'auto' : 'smooth'
}

function scrollToLatest(behavior: ScrollBehavior) {
  const container = timelineScroll.value
  if (!container) return
  followingLatest.value = true
  pendingRecordCount.value = 0
  container.scrollTo({ top: container.scrollHeight, behavior })
  previousScrollTop = container.scrollTop
}

function handleTimelineScroll() {
  const container = timelineScroll.value
  if (!container) return
  if (container.scrollTop < previousScrollTop) followingLatest.value = false
  if (isNearTimelineEnd(container)) {
    followingLatest.value = true
    pendingRecordCount.value = 0
  }
  previousScrollTop = container.scrollTop
}

function audioAttachments(event: CommandEvent) {
  return (event.attachments || []).filter((attachment) => attachment.type === 'audio')
}
</script>

<template>
  <div class="timeline">
    <div ref="timelineScroll" class="timeline-scroll" aria-live="polite" @scroll.passive="handleTimelineScroll">
      <div v-if="loading && !timelineItems.length" class="empty-line">
        <span class="empty-icon" aria-hidden="true"><el-icon><Clock24Regular /></el-icon></span>
        <strong>{{ t('commandCenter.timeline.loading') }}</strong>
      </div>
      <div v-else-if="!timelineItems.length" class="empty-state">
        <span class="empty-icon" aria-hidden="true"><el-icon><Bot24Regular /></el-icon></span>
        <strong>{{ t('commandCenter.timeline.empty') }}</strong>
        <span>{{ t('commandCenter.timeline.emptyHint') }}</span>
      </div>
      <div v-else class="timeline-track">
        <article
          v-for="item in timelineItems"
          :key="item.key"
          :data-timeline-key="item.key"
          class="timeline-event"
          :class="`tone-${item.presentation.tone}`"
        >
          <span class="event-marker" aria-hidden="true">
            <el-icon v-if="item.presentation.tone === 'sent'"><Send24Regular /></el-icon>
            <el-icon v-else-if="item.presentation.tone === 'running'"><Clock24Regular /></el-icon>
            <el-icon v-else-if="item.presentation.tone === 'waiting'"><Clock24Regular /></el-icon>
            <el-icon v-else-if="item.presentation.tone === 'parsed'"><Chat24Regular /></el-icon>
            <el-icon v-else-if="item.presentation.tone === 'manual'"><Edit24Regular /></el-icon>
            <el-icon v-else-if="item.presentation.tone === 'danger'"><ErrorCircle24Regular /></el-icon>
            <el-icon v-else><CheckmarkCircle24Regular /></el-icon>
          </span>

          <div class="event-card">
            <header>
              <div class="event-heading">
                <strong>{{ item.kind === 'balance' ? t('commandCenter.timeline.carrierBalance') : item.presentation.title }}</strong>
                <span v-if="item.kind === 'command'" class="event-source">
                  {{ commandSourceLabel(item.event.execution?.source) }}
                </span>
              </div>
              <time>{{ formatDeviceDateTime(item.createdAt) }}</time>
            </header>
            <template v-if="item.kind === 'command'">
              <pre>{{ item.presentation.detail }}</pre>
              <CommandAudioPlayer
                v-for="attachment in audioAttachments(item.event)"
                :key="attachment.recording"
                :attachment="attachment"
              />
              <span v-if="item.event.execution?.command" class="event-command">
                /{{ item.event.execution.command }}
              </span>
            </template>
            <BalanceMessage v-else :query="item.query" />
          </div>
        </article>
      </div>
    </div>
    <el-button
      v-if="pendingRecordCount"
      class="new-records"
      type="primary"
      round
      @click="scrollToLatest(preferredScrollBehavior())"
    >
      {{ t('commandCenter.timeline.newRecords', { count: pendingRecordCount }) }}
    </el-button>
  </div>
</template>

<style scoped>
.timeline { position: relative; min-height: 0; display: flex; flex-direction: column; }
.timeline-scroll {
  position: relative;
  min-height: 0;
  overflow: auto;
  padding-inline: 12px;
  overscroll-behavior: contain;
  scrollbar-width: thin;
}
.timeline-track { display: grid; }
.timeline-event { position: relative; min-width: 0; padding-inline-start: 25px; border-bottom: 1px solid var(--ui-border-muted); color: var(--ui-success); }
.event-marker { position: absolute; top: 12px; inset-inline-start: 1px; display: grid; place-items: center; }
.event-marker .el-icon { font-size: 16px; }
.event-card { min-width: 0; padding: 9px 0; }
.event-card header { display: flex; align-items: baseline; justify-content: space-between; gap: 12px; }
.event-card header strong { color: currentColor; font-size: 13px; font-weight: 700; }
.event-heading { min-width: 0; display: flex; flex-wrap: wrap; align-items: baseline; gap: 2px 8px; }
.event-source { color: var(--ui-muted); font-size: var(--ui-font-caption); }
.event-card time { flex: 0 0 auto; color: var(--ui-muted); font: var(--ui-font-caption) ui-monospace, SFMono-Regular, Menlo, monospace; }
.event-card pre {
  margin: 3px 0 0;
  color: var(--ui-text-muted);
  font: var(--ui-font-body-sm)/1.5 ui-monospace, SFMono-Regular, Menlo, monospace;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
}
.event-command { display: inline-block; margin-top: 7px; color: var(--ui-muted); font: var(--ui-font-body-sm) ui-monospace, SFMono-Regular, Menlo, monospace; }
.tone-sent { color: var(--ui-communication); }
.tone-running, .tone-waiting { color: var(--ui-warning); }
.tone-parsed { color: var(--ui-info); }
.tone-manual { color: var(--ui-primary); }
.tone-success { color: var(--ui-success); }
.tone-danger { color: var(--ui-danger); }
.empty-state, .empty-line {
  min-height: 140px;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 7px;
  color: var(--ui-muted);
  text-align: center;
}
.empty-icon {
  width: 42px;
  height: 42px;
  margin-bottom: 3px;
  border: 1px solid var(--ui-border);
  border-radius: var(--ui-radius-md);
  display: grid;
  place-items: center;
  color: var(--ui-primary);
}
.empty-icon .el-icon { font-size: 22px; }
.empty-state strong, .empty-line strong { color: var(--ui-text); font-size: 13px; }
.empty-state > span:last-child { font-size: var(--ui-font-caption); }
.new-records {
  position: absolute;
  z-index: 10;
  left: 50%;
  bottom: 12px;
  min-height: 36px;
  transform: translateX(-50%);
}
@media (max-width: 640px) {
  .event-card header { align-items: flex-start; flex-direction: column; gap: 2px; }
  .new-records { min-height: 44px; }
}
@media (prefers-reduced-motion: reduce) {
  .timeline-scroll { scroll-behavior: auto; }
}
</style>
