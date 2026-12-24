<script setup lang="ts">
import type { HTMLAttributes } from 'vue'
import { cn } from 'cn'
import { t } from '../../../i18n'
import TableCell from './TableCell.vue'
import TableRow from './TableRow.vue'

const props = withDefaults(defineProps<{
  // Number of columns the message spans; pass the column count of the table.
  colspan?: number
  class?: HTMLAttributes['class']
}>(), {
  colspan: 1
})
</script>

<template>
  <TableRow data-slot="table-empty" class="hover:bg-transparent">
    <TableCell :colspan="props.colspan" :class="cn('p-4 text-sm text-muted-foreground', props.class)">
      <div class="flex items-center justify-center py-10">
        <slot>{{ t('ui.noData') }}</slot>
      </div>
    </TableCell>
  </TableRow>
</template>
