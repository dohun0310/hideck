<script setup lang="ts">
import type { PaginationPrevProps } from 'reka-ui'
import type { HTMLAttributes } from 'vue'
import type { ButtonVariants } from '../button'
import { ChevronLeftIcon } from '@lucide/vue'
import { reactiveOmit } from '@vueuse/core'
import { cn } from 'cn'
import { PaginationPrev, useForwardProps } from 'reka-ui'
import { t } from '../../../i18n'
import { buttonVariants } from '../button'

const props = withDefaults(defineProps<PaginationPrevProps & {
  size?: ButtonVariants['size']
  class?: HTMLAttributes['class']
}>(), {
  size: 'default'
})

const delegatedProps = reactiveOmit(props, 'class', 'size')
const forwarded = useForwardProps(delegatedProps)
</script>

<template>
  <PaginationPrev
    data-slot="pagination-previous"
    :aria-label="t('ui.previousPage')"
    v-bind="forwarded"
    :class="cn(buttonVariants({ variant: 'outline', size }), 'gap-1 px-2.5 sm:pl-2.5', props.class)"
  >
    <slot>
      <ChevronLeftIcon />
      <span class="hidden sm:block">{{ t('ui.previous') }}</span>
    </slot>
  </PaginationPrev>
</template>
