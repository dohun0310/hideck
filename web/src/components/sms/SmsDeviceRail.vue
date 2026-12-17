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
    <label id="sms-device-label" for="sms-device">{{ t('messaging.sms.rail.devices') }}</label>
    <el-select
      id="sms-device"
      :model-value="selectedId"
      aria-labelledby="sms-device-label"
      @update:model-value="(value: string) => emit('select', value)"
    >
      <el-option v-for="item in items" :key="item.id" :value="item.id" :label="`${item.label} · ${item.detail}`" />
    </el-select>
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
.sms-device-filter .el-select { width: 100%; }
</style>
