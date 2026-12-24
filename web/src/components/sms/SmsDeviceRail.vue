<script setup lang="ts">
import { t } from '../../i18n'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '../ui/select'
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
    <label id="sms-device-label" for="sms-device">{{ t('messaging.sms.rail.devices') }}</label>
    <Select
      :model-value="selectedId"
      @update:model-value="(value) => emit('select', String(value ?? ''))"
    >
      <SelectTrigger id="sms-device" class="sms-device-trigger w-full" aria-labelledby="sms-device-label">
        <SelectValue />
      </SelectTrigger>
      <SelectContent>
        <SelectItem v-for="item in items" :key="item.id" :value="item.id">{{ `${item.label} · ${item.detail}` }}</SelectItem>
      </SelectContent>
    </Select>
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
.sms-device-trigger { min-height: 44px; background: var(--ui-surface); color: var(--ui-text); }
</style>
