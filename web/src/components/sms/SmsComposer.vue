<script setup lang="ts">
import { t } from '../../i18n'
import { Send24Regular } from '@vicons/fluent'

defineProps<{
  modelValue: string
  encoding: string
  parts: number
  length: number
  sending: boolean
}>()

const emit = defineEmits<{
  'update:modelValue': [value: string]
  send: []
}>()

function sendOnEnter(event: Event) {
  if (!(event instanceof KeyboardEvent) || event.isComposing || event.keyCode === 229 || event.repeat) return
  event.preventDefault()
  emit('send')
}

function updateMessage(value: unknown) {
  emit('update:modelValue', String(value || ''))
}
</script>

<template>
  <footer class="sms-composer">
    <el-input
      :model-value="modelValue"
      type="textarea"
      :autosize="{ minRows: 1, maxRows: 6 }"
      resize="none"
      :placeholder="t('messaging.sms.composer.placeholder')"
      :aria-label="t('messaging.sms.composer.aria')"
      @update:model-value="updateMessage"
      @keydown.enter.exact="sendOnEnter"
    />
    <button type="button" class="sms-send" :disabled="sending || !modelValue.trim()" @click="emit('send')">
      <el-icon><Send24Regular /></el-icon>
      <span>{{ sending ? t('messaging.sms.composer.sending') : t('messaging.sms.composer.send') }}</span>
    </button>
    <div class="sms-composer-meta">
      <span>{{ t('messaging.sms.estimate', { encoding, parts, length }) }}</span>
      <span>{{ t('messaging.sms.composer.shortcut') }}</span>
    </div>
  </footer>
</template>

<style scoped>
.sms-composer {
  padding: 12px 14px 10px;
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto;
  gap: 8px 10px;
  border-top: 1px solid var(--ui-border);
  background: var(--ui-surface);
}

.sms-send {
  min-width: 82px;
  min-height: 44px;
  padding: 0 14px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 7px;
  align-self: end;
  border: 1px solid var(--ui-primary);
  border-radius: var(--ui-radius-md);
  background: var(--ui-primary-solid);
  color: var(--ui-on-primary);
  cursor: pointer;
  font-weight: 700;
}

.sms-send:focus-visible { outline: 2px solid var(--ui-primary); outline-offset: 2px; }
.sms-send:disabled { cursor: not-allowed; opacity: .5; }
.sms-composer :deep(.el-textarea__inner) { min-height: 44px !important; padding: 11px 12px; }
.sms-composer-meta { grid-column: 1 / -1; display: flex; justify-content: space-between; gap: 12px; color: var(--ui-text-muted); font-size: var(--ui-font-caption); }

@media (max-width: 520px) {
  .sms-composer {
    padding: 10px 9px;
    grid-template-columns: minmax(0, 1fr) 48px;
  }
  .sms-send { min-width: 48px; width: 48px; min-height: 44px; padding: 0; }
  .sms-send span { position: absolute; width: 1px; height: 1px; overflow: hidden; clip-path: inset(50%); }
  .sms-composer-meta span:last-child { display: none; }
}
</style>
