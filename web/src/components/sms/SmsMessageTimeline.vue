<script setup lang="ts">
import { t } from '../../i18n'
import { onUnmounted } from 'vue'
import { Trash2Icon } from '@lucide/vue'
import { Button } from '../ui/button'
import type { SMSMessage } from '../../types/api'
import { formatDeviceDateTime } from '../../utils/deviceTime'
import EmptyState from '../EmptyState.vue'
import SmsMmsContent from './SmsMmsContent.vue'
import { isMmsNotification, mmsNotificationText } from '../../utils/smsMms'

defineProps<{
  groups: readonly Readonly<{ date: string; items: SMSMessage[] }>[]
  loading: boolean
  canLoadMore: boolean
  loadingMore: boolean
  deletingId: number | null
  highlightedId?: number
}>()

const emit = defineEmits<{
  loadMore: []
  delete: [message: SMSMessage]
  openActions: [message: SMSMessage]
}>()

const LONG_PRESS_MS = 450
const LONG_PRESS_MOVE_PX = 10
let longPressTimer: ReturnType<typeof setTimeout> | null = null
let startX = 0
let startY = 0

function clearLongPress() {
  if (longPressTimer == null) return
  clearTimeout(longPressTimer)
  longPressTimer = null
}

function beginLongPress(message: SMSMessage, event: PointerEvent) {
  if (event.pointerType === 'mouse') return
  clearLongPress()
  startX = event.clientX
  startY = event.clientY
  longPressTimer = setTimeout(() => {
    longPressTimer = null
    emit('openActions', message)
    navigator.vibrate?.(20)
  }, LONG_PRESS_MS)
}

function moveLongPress(event: PointerEvent) {
  if (longPressTimer == null) return
  if (Math.abs(event.clientX - startX) > LONG_PRESS_MOVE_PX || Math.abs(event.clientY - startY) > LONG_PRESS_MOVE_PX) {
    clearLongPress()
  }
}

function deliveryLabel(message: SMSMessage): string {
  if (message.type !== 2) return t('messaging.sms.timeline.received')
  if (message.status === 2) return t('messaging.sms.timeline.submitted')
  if (message.status === 3) return t('messaging.sms.timeline.sendFailed')
  return t('messaging.sms.timeline.unconfirmed')
}

function deliveryTone(message: SMSMessage): string {
  if (message.type !== 2) return 'is-received'
  if (message.status === 2) return 'is-success'
  if (message.status === 3) return 'is-danger'
  return 'is-muted'
}

onUnmounted(clearLongPress)
</script>

<template>
  <div class="sms-timeline">
    <div v-if="loading && groups.length === 0" class="sms-timeline-notice" role="status">{{ t('messaging.sms.timeline.loading') }}</div>
    <EmptyState
      v-else-if="groups.length === 0"
      class="sms-timeline-empty"
      :title="t('messaging.sms.timeline.emptyTitle')"
      :subtitle="t('messaging.sms.timeline.emptySubtitle')"
    />

    <div v-if="canLoadMore" class="sms-load-more">
      <Button variant="ghost" class="sms-load-more-button" :loading="loadingMore" @click="emit('loadMore')">{{ t('messaging.sms.timeline.loadMore') }}</Button>
    </div>

    <section v-for="group in groups" :key="group.date" class="sms-day-group">
      <time class="sms-day-label">{{ group.date }}</time>
      <article
        v-for="message in group.items"
        :key="message.id"
        class="sms-message"
        :class="[message.type === 1 ? 'is-incoming' : 'is-outgoing', { 'is-highlighted': message.id === highlightedId }]"
        @pointerdown="(event) => beginLongPress(message, event)"
        @pointermove="moveLongPress"
        @pointerup="clearLongPress"
        @pointercancel="clearLongPress"
      >
        <SmsMmsContent v-if="isMmsNotification(message)" :message-id="message.id" :summary="mmsNotificationText(message.content)" />
        <p v-else class="sms-message-body">{{ message.content }}</p>
        <div class="sms-message-meta">
          <strong>{{ message.type === 1 ? (message.sender || t('messaging.sms.timeline.incoming')) : (message.device_name || t('messaging.sms.timeline.outgoing')) }}</strong>
          <time>{{ formatDeviceDateTime(message.timestamp) }}</time>
          <span :class="deliveryTone(message)">{{ deliveryLabel(message) }}</span>
          <button
            type="button"
            class="sms-message-delete"
            :disabled="deletingId === message.id"
            :aria-label="t('messaging.sms.timeline.deleteAria', { id: message.id })"
            :title="t('messaging.sms.deleteMessage')"
            @pointerdown.stop @click="emit('delete', message)"
          >
            <Trash2Icon class="size-4" aria-hidden="true" />
          </button>
        </div>
      </article>
    </section>
  </div>
</template>

<style scoped>
.sms-timeline { padding: 16px clamp(12px, 3vw, 28px); }
.sms-timeline-notice,
.sms-timeline-empty { min-height: 150px; display: grid; place-items: center; color: var(--ui-text-muted); font-size: var(--ui-font-body-sm); }
.sms-load-more { display: flex; justify-content: center; }
.sms-load-more-button { min-height: 44px; }
.sms-day-group + .sms-day-group { margin-top: 18px; }
.sms-day-label { display: block; color: var(--ui-text-muted); text-align: center; font-size: var(--ui-font-caption); }

.sms-message { width: fit-content; max-width: min(86%, 65ch); margin-top: 12px; }
.sms-message.is-outgoing { margin-inline-start: auto; }
.sms-message.is-highlighted .sms-message-body,
.sms-message.is-highlighted .sms-mms-bubble { outline: 2px solid var(--ui-primary); outline-offset: 2px; }
.sms-message-body,
.sms-message .sms-mms-bubble {
  margin: 0;
  padding: 9px 12px;
  border: 1px solid var(--ui-border);
  border-radius: var(--ui-radius-sm);
  background: var(--ui-surface);
  color: var(--ui-text);
  font-size: var(--ui-font-body);
  line-height: 1.55;
  overflow-wrap: anywhere;
  white-space: pre-wrap;
}
.sms-message.is-outgoing .sms-message-body { background: var(--ui-surface-muted); }
.sms-message-meta {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 0 7px;
  color: var(--ui-text-muted);
  font-size: var(--ui-font-caption);
}
.sms-message.is-outgoing .sms-message-meta { justify-content: flex-end; }
.sms-message-meta strong { overflow-wrap: anywhere; font-weight: 600; }
.sms-message-meta time { font-variant-numeric: tabular-nums; }
.sms-message-meta .is-success { color: var(--ui-success); }
.sms-message-meta .is-danger { color: var(--ui-danger); }
.sms-message-delete {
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
.sms-message-delete:hover { color: var(--ui-danger); }
.sms-message-delete:focus-visible { outline: 2px solid var(--ui-primary); outline-offset: -2px; }
.sms-message-delete:disabled { opacity: .55; cursor: wait; }

@media (max-width: 520px) {
  .sms-message { max-width: 96%; }
}
</style>
