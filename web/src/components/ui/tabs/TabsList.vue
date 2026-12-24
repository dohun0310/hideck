<script setup lang="ts">
import type { TabsListProps } from 'reka-ui'
import type { HTMLAttributes } from 'vue'
import type { TabsListVariants } from '.'
import { reactiveOmit } from '@vueuse/core'
import { cn } from 'cn'
import { TabsList, useForwardProps } from 'reka-ui'
import { tabsListVariants } from '.'

const props = withDefaults(
  defineProps<TabsListProps & { variant?: TabsListVariants['variant']; class?: HTMLAttributes['class'] }>(),
  { variant: 'default' }
)

const delegatedProps = reactiveOmit(props, 'class', 'variant')
// useForwardProps drops Vue's implicit `false` for unset booleans so reka keeps its `loop: true` default.
const forwardedProps = useForwardProps(delegatedProps)
</script>

<template>
  <TabsList
    data-slot="tabs-list"
    :data-variant="variant"
    v-bind="forwardedProps"
    :class="cn(tabsListVariants({ variant }), props.class)"
  >
    <slot />
  </TabsList>
</template>
