<script setup lang="ts">
import type { PaginationLastProps } from 'reka-ui'
import type { HTMLAttributes } from 'vue'
import type { ButtonVariants } from '../button'
import { ChevronsRightIcon } from '@lucide/vue'
import { reactiveOmit } from '@vueuse/core'
import { cn } from 'cn'
import { PaginationLast, useForwardProps } from 'reka-ui'
import { t } from '../../../i18n'
import { buttonVariants } from '../button'

const props = withDefaults(defineProps<PaginationLastProps & {
  size?: ButtonVariants['size']
  class?: HTMLAttributes['class']
}>(), {
  size: 'icon'
})

const delegatedProps = reactiveOmit(props, 'class', 'size')
const forwarded = useForwardProps(delegatedProps)
</script>

<template>
  <PaginationLast
    data-slot="pagination-last"
    :aria-label="t('ui.lastPage')"
    v-bind="forwarded"
    :class="cn(buttonVariants({ variant: 'outline', size }), props.class)"
  >
    <slot>
      <ChevronsRightIcon />
    </slot>
  </PaginationLast>
</template>
