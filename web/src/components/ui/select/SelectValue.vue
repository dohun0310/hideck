<script setup lang="ts">
import type { SelectValueProps } from 'reka-ui'
import { SelectValue } from 'reka-ui'
import { t } from '../../../i18n'

const props = defineProps<SelectValueProps>()
</script>

<template>
  <SelectValue
    v-slot="slotProps"
    data-slot="select-value"
    v-bind="props"
    :placeholder="props.placeholder ?? t('ui.selectPlaceholder')"
  >
    <slot v-bind="slotProps" />
  </SelectValue>
</template>
