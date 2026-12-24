<script setup lang="ts">
import type { PaginationEllipsisProps } from 'reka-ui'
import type { HTMLAttributes } from 'vue'
import { MoreHorizontalIcon } from '@lucide/vue'
import { reactiveOmit } from '@vueuse/core'
import { cn } from 'cn'
import { PaginationEllipsis } from 'reka-ui'
import { t } from '../../../i18n'

const props = withDefaults(defineProps<PaginationEllipsisProps & { class?: HTMLAttributes['class'] }>(), {
  as: 'span'
})

const delegatedProps = reactiveOmit(props, 'class')
</script>

<template>
  <PaginationEllipsis
    data-slot="pagination-ellipsis"
    aria-hidden="true"
    v-bind="delegatedProps"
    :class="cn('flex size-9 items-center justify-center', props.class)"
  >
    <slot>
      <MoreHorizontalIcon class="size-4" />
      <span class="sr-only">{{ t('ui.morePages') }}</span>
    </slot>
  </PaginationEllipsis>
</template>
