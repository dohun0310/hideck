<script setup lang="ts">
import { t } from '../../i18n'
import { ArrowDownIcon, ArrowLeftIcon, RefreshCwIcon, Trash2Icon } from '@lucide/vue'
import type { SmsConversationContext } from '../../utils/smsPresentation'

defineProps<{
  peer: string
  context: SmsConversationContext
  loading: boolean
  showBack: boolean
}>()

const emit = defineEmits<{
  back: []
  refresh: []
  latest: []
  delete: []
}>()
</script>

<template>
  <header class="sms-conversation-header">
    <div class="sms-conversation-identity">
      <button v-if="showBack" type="button" class="sms-header-icon sms-back" :aria-label="t('messaging.sms.header.back')" @click="emit('back')">
        <ArrowLeftIcon class="size-4" aria-hidden="true" />
      </button>
      <div class="sms-conversation-copy">
        <h1 id="sms-conversation-title">{{ peer || t('messaging.sms.selectConversation') }}</h1>
        <span v-if="peer">{{ context.deviceLabel }} · {{ context.operatorLabel }}</span>
      </div>
    </div>

    <div v-if="peer" class="sms-context-and-actions">
      <nav :aria-label="t('messaging.sms.header.actions')">
        <button type="button" class="sms-header-icon" :disabled="loading" :aria-label="t('messaging.sms.header.refreshAria')" :title="t('common.refresh')" @click="emit('refresh')">
          <RefreshCwIcon class="size-4" :class="{ 'animate-spin': loading }" aria-hidden="true" />
        </button>
        <button type="button" class="sms-header-icon" :aria-label="t('messaging.sms.header.latestAria')" :title="t('messaging.sms.header.latest')" @click="emit('latest')">
          <ArrowDownIcon class="size-4" aria-hidden="true" />
        </button>
        <button type="button" class="sms-header-icon is-danger" :aria-label="t('messaging.sms.header.deleteAria')" :title="t('messaging.sms.deleteThread')" @click="emit('delete')">
          <Trash2Icon class="size-4" aria-hidden="true" />
        </button>
      </nav>
    </div>
    <div v-if="peer" class="sms-runtime-facts" :aria-label="t('messaging.sms.header.runtime')">
      <span :class="`is-${context.smsTone}`">{{ context.smsLabel }}</span>
      <span :class="`is-${context.imsTone}`">{{ context.imsLabel }}</span>
    </div>
  </header>
</template>

<style scoped>
.sms-conversation-header {
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto;
  align-items: center;
  column-gap: 4px;
  padding: 9px clamp(8px, 2vw, 20px);
  border-bottom: 1px solid var(--ui-border);
}
.sms-conversation-identity { min-width: 0; display: flex; align-items: center; gap: 4px; }
.sms-conversation-copy { min-width: 0; }
.sms-conversation-copy h1,
.sms-conversation-copy span { display: block; margin: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.sms-conversation-copy h1 { color: var(--ui-text); font-size: var(--ui-font-title); font-weight: 650; }
.sms-conversation-copy span { color: var(--ui-text-muted); font-size: var(--ui-font-caption); }
.sms-runtime-facts {
  grid-column: 1 / -1;
  display: flex;
  flex-wrap: wrap;
  gap: 0 12px;
  color: var(--ui-text-muted);
  font-size: var(--ui-font-caption);
}
.sms-runtime-facts .is-success { color: var(--ui-success); }
.sms-runtime-facts .is-danger { color: var(--ui-danger); }
.sms-context-and-actions nav { display: flex; }
.sms-header-icon {
  flex: none;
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
.sms-header-icon:hover { background: var(--ui-surface-muted); color: var(--ui-text); }
.sms-header-icon:focus-visible { outline: 2px solid var(--ui-primary); outline-offset: -2px; }
.sms-header-icon:disabled { cursor: wait; opacity: .55; }
.sms-header-icon.is-danger:hover { color: var(--ui-danger); }
</style>
