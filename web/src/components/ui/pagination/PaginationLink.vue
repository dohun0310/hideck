<script setup lang="ts">
import type { PaginationListItemProps } from 'reka-ui'
import type { HTMLAttributes } from 'vue'
import type { ButtonVariants } from '../button'
import { reactiveOmit } from '@vueuse/core'
import { cn } from 'cn'
import { PaginationListItem } from 'reka-ui'
import { t } from '../../../i18n'
import { buttonVariants } from '../button'

const props = withDefaults(defineProps<PaginationListItemProps & {
  size?: ButtonVariants['size']
  isActive?: boolean
  class?: HTMLAttributes['class']
}>(), {
  size: 'icon'
})

const delegatedProps = reactiveOmit(props, 'class', 'size', 'isActive')
</script>

<template>
  <PaginationListItem
    data-slot="pagination-link"
    :data-active="isActive || undefined"
    :aria-label="t('ui.page', { page: value })"
    v-bind="delegatedProps"
    :class="cn(buttonVariants({ variant: isActive ? 'default' : 'outline', size }), props.class)"
  >
    <slot>{{ value }}</slot>
  </PaginationListItem>
</template>
