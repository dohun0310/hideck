<script setup lang="ts">
import { t } from '../../i18n'
import { computed, onUnmounted } from 'vue'
import { MailIcon, PlusIcon, SearchIcon, Trash2Icon } from '@lucide/vue'
import { RecycleScroller } from 'vue-virtual-scroller'
import type { SmsThreadVM } from '../../types/view-model'
import { formatDeviceTime } from '../../utils/deviceTime'
import { smsUnreadBadge } from '../../utils/smsPresentation'
import EmptyState from '../EmptyState.vue'
import ListSkeleton from '../ListSkeleton.vue'
import { Button } from '../ui/button'
import { InputGroup, InputGroupAddon, InputGroupInput } from '../ui/input-group'

type SmsThreadListItem = SmsThreadVM & Readonly<{ unreadCount?: number }>

const props = defineProps<{
  items: readonly SmsThreadListItem[]
  selectedKey: string
  modelValue: string
  loading: boolean
  deletingKey: string | null
}>()

const scrollerItems = computed(() => Array.from(props.items))

const emit = defineEmits<{
  'update:modelValue': [value: string]
  select: [key: string]
  delete: [thread: SmsThreadListItem]
  openActions: [thread: SmsThreadListItem]
  newMessage: []
}>()

const LONG_PRESS_MS = 450
const LONG_PRESS_MOVE_PX = 10
let longPressTimer: ReturnType<typeof setTimeout> | null = null
let lastLongPressedKey = ''
let longPressStartX = 0
let longPressStartY = 0

function clearLongPress() {
  if (longPressTimer == null) return
  clearTimeout(longPressTimer)
  longPressTimer = null
}

function startLongPress(thread: SmsThreadListItem, event: PointerEvent) {
  lastLongPressedKey = ''
  if (event.pointerType === 'mouse') return
  clearLongPress()
  longPressStartX = event.clientX
  longPressStartY = event.clientY
  longPressTimer = setTimeout(() => {
    longPressTimer = null
    lastLongPressedKey = thread.key
    emit('openActions', thread)
    if (typeof navigator !== 'undefined' && typeof navigator.vibrate === 'function') {
      navigator.vibrate(20)
    }
  }, LONG_PRESS_MS)
}

function moveLongPress(event: PointerEvent) {
  if (longPressTimer == null) return
  const movedX = Math.abs(event.clientX - longPressStartX)
  const movedY = Math.abs(event.clientY - longPressStartY)
  if (movedX > LONG_PRESS_MOVE_PX || movedY > LONG_PRESS_MOVE_PX) clearLongPress()
}

function updateSearch(value: unknown) {
  emit('update:modelValue', String(value || ''))
}

onUnmounted(clearLongPress)
</script>

<template>
  <section class="sms-thread-list" :aria-label="t('messaging.sms.threads.aria')">
    <header class="sms-thread-toolbar">
      <InputGroup class="sms-thread-search">
        <InputGroupAddon><SearchIcon aria-hidden="true" /></InputGroupAddon>
        <InputGroupInput
          :model-value="modelValue"
          :placeholder="t('messaging.sms.threads.searchPlaceholder')"
          clearable
          :aria-label="t('messaging.sms.threads.searchAria')"
          @update:model-value="updateSearch"
        />
      </InputGroup>
      <Button class="sms-new-message" :aria-label="t('messaging.sms.threads.newAria')" @click="emit('newMessage')">
        <PlusIcon class="size-4" aria-hidden="true" />
        <span>{{ t('messaging.sms.threads.new') }}</span>
      </Button>
    </header>

    <ListSkeleton v-if="loading && items.length === 0" class="sms-thread-skeleton" :rows="6" />

    <div v-else-if="items.length === 0" class="sms-thread-empty">
      <EmptyState :title="t('messaging.sms.threads.emptyTitle')" :subtitle="t('messaging.sms.threads.emptySubtitle')">
        <template #icon><MailIcon class="size-[26px]" aria-hidden="true" /></template>
      </EmptyState>
    </div>

    <RecycleScroller
      v-else
      :items="scrollerItems"
      :item-size="76"
      key-field="key"
      class="sms-thread-scroll"
    >
      <template #default="{ item: thread }">
        <article
          class="sms-thread-row"
          :class="{ 'is-active': selectedKey === thread.key }"
          @pointerdown="(event) => startLongPress(thread, event)"
          @pointermove="moveLongPress"
          @pointerup="clearLongPress"
          @pointercancel="clearLongPress"
        >
          <button
            type="button"
            class="sms-thread-select"
            :aria-current="selectedKey === thread.key ? 'true' : undefined"
            @click="(event) => { if (!event.detail || lastLongPressedKey !== thread.key) emit('select', thread.key) }"
          >
            <span class="sms-thread-copy">
              <strong>{{ thread.peer || t('messaging.sms.threads.unknownContact') }}</strong>
              <small>{{ thread.lastMessage || t('messaging.sms.threads.noContent') }}</small>
              <small>{{ thread.localPhone || thread.lastDeviceName || t('messaging.sms.threads.noDevice') }}</small>
            </span>
            <span class="sms-thread-meta">
              <time>{{ formatDeviceTime(thread.lastTs, { fallback: t('messaging.sms.threads.unknownTime') }) }}</time>
              <strong v-if="smsUnreadBadge(thread.unreadCount || 0)" class="sms-unread-count" :aria-label="`${smsUnreadBadge(thread.unreadCount || 0)} · ${t('messaging.sms.threads.unread')}`">
                {{ Math.min(smsUnreadBadge(thread.unreadCount || 0), 99) }}
              </strong>
            </span>
          </button>
          <button
            type="button"
            class="sms-thread-delete"
            :class="{ 'is-loading': deletingKey === thread.key }"
            :disabled="deletingKey === thread.key"
            :aria-label="t('messaging.sms.threads.deleteAria', { peer: thread.peer })"
            :title="t('messaging.sms.deleteThread')"
            @pointerdown.stop @click.stop="emit('delete', thread)"
          >
            <Trash2Icon class="size-4" aria-hidden="true" />
          </button>
        </article>
      </template>
    </RecycleScroller>
  </section>
</template>

<style scoped>
.sms-thread-list { min-height: 0; flex: 1; display: flex; flex-direction: column; }
.sms-thread-toolbar {
  padding: 10px 14px 12px;
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto;
  gap: 8px;
  border-bottom: 1px solid var(--ui-border);
}
.sms-thread-search { height: 44px; background: var(--ui-surface); }
.sms-new-message { min-height: 44px; }
.sms-thread-scroll { min-height: 0; flex: 1; overflow: auto; scrollbar-width: thin; }
.sms-thread-skeleton { overflow: hidden; }
.sms-thread-empty { min-height: 0; flex: 1; display: grid; place-items: center; padding: 14px; overflow: auto; }

.sms-thread-row {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 44px;
  align-items: center;
  height: 76px;
  border-bottom: 1px solid var(--ui-border-muted);
}
.sms-thread-row.is-active { background: var(--ui-surface-muted); box-shadow: inset 2px 0 var(--ui-text); }
.sms-thread-select {
  min-width: 0;
  height: 100%;
  padding: 6px 2px 6px 14px;
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto;
  align-items: start;
  align-content: center;
  gap: 8px;
  border: 0;
  background: none;
  color: var(--ui-text);
  cursor: pointer;
  text-align: left;
}
.sms-thread-copy strong,
.sms-thread-copy small {
  display: block;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.sms-thread-copy strong { font-size: var(--ui-font-body); }
.sms-thread-copy small { color: var(--ui-text-muted); font-size: var(--ui-font-caption); line-height: 1.4; }
.sms-thread-meta { display: grid; justify-items: end; gap: 3px; }
.sms-thread-meta time { color: var(--ui-text-muted); font-size: var(--ui-font-caption); font-variant-numeric: tabular-nums; white-space: nowrap; }
.sms-unread-count { color: var(--ui-text); font-size: var(--ui-font-caption); }
.sms-thread-delete {
  width: 44px;
  height: 44px;
  display: grid;
  place-items: center;
  border: 0;
  border-radius: var(--ui-radius-sm);
  background: none;
  color: var(--ui-text-muted);
  cursor: pointer;
}
.sms-thread-delete:hover { color: var(--ui-danger); }
.sms-thread-delete.is-loading { cursor: wait; opacity: .55; }
.sms-thread-select:focus-visible, .sms-thread-delete:focus-visible { outline: 2px solid var(--ui-primary); outline-offset: -2px; }

@media (hover: hover) and (pointer: fine) {
  .sms-thread-row:hover { background: var(--ui-surface-muted); }
}
</style>
