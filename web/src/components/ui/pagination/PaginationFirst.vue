<script setup lang="ts">
import type { PaginationFirstProps } from 'reka-ui'
import type { HTMLAttributes } from 'vue'
import type { ButtonVariants } from '../button'
import { ChevronsLeftIcon } from '@lucide/vue'
import { reactiveOmit } from '@vueuse/core'
import { cn } from 'cn'
import { PaginationFirst, useForwardProps } from 'reka-ui'
import { t } from '../../../i18n'
import { buttonVariants } from '../button'

const props = withDefaults(defineProps<PaginationFirstProps & {
  size?: ButtonVariants['size']
  class?: HTMLAttributes['class']
}>(), {
  size: 'icon'
})

const delegatedProps = reactiveOmit(props, 'class', 'size')
const forwarded = useForwardProps(delegatedProps)
</script>

<template>
  <PaginationFirst
    data-slot="pagination-first"
    :aria-label="t('ui.firstPage')"
    v-bind="forwarded"
    :class="cn(buttonVariants({ variant: 'outline', size }), props.class)"
  >
    <slot>
      <ChevronsLeftIcon />
    </slot>
  </PaginationFirst>
</template>
