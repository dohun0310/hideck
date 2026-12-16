<script setup lang="ts">
import { t } from '../../i18n'
import type { SmsDeviceChannelPresentation } from '../../utils/smsPresentation'

defineProps<{
  items: readonly SmsDeviceChannelPresentation[]
  selectedId: string
}>()

const emit = defineEmits<{
  select: [deviceId: string]
}>()
</script>

<template>
  <div class="sms-device-filter">
    <label for="sms-device">{{ t('messaging.sms.rail.devices') }}</label>
    <select
      id="sms-device"
      :value="selectedId"
      @change="emit('select', ($event.target as HTMLSelectElement).value)"
    >
      <option v-for="item in items" :key="item.id" :value="item.id">
        {{ item.label }} · {{ item.detail }}
      </option>
    </select>
  </div>
</template>

<style scoped>
.sms-device-filter {
  display: grid;
  gap: 4px;
  padding: 12px 14px 0;
  color: var(--ui-text-muted);
  font-size: var(--ui-font-caption);
}
.sms-device-filter select {
  width: 100%;
  min-height: 44px;
  padding: 0 8px;
  border: 1px solid var(--ui-control-border);
  border-radius: var(--ui-radius-md);
  background: var(--ui-surface);
  color: var(--ui-text);
  font-size: var(--ui-font-body-sm);
  text-overflow: ellipsis;
}
.sms-device-filter select:focus-visible { outline: 2px solid var(--ui-primary); outline-offset: 2px; }
</style>
