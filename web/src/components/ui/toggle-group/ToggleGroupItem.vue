<script setup lang="ts">
import type { ToggleGroupItemProps } from 'reka-ui'
import type { HTMLAttributes } from 'vue'
import type { ToggleVariants } from '../toggle'
import { reactiveOmit } from '@vueuse/core'
import { computed, inject } from 'vue'
import { cn } from 'cn'
import { ToggleGroupItem, useForwardProps } from 'reka-ui'
import { toggleGroupContextKey } from '.'
import { toggleVariants } from '../toggle'

// Items toggle on Reka's plain click, so the iOS fast-tap correction of Toggle does not apply here.
// For lists tapped in quick succession (weekday chips), place standalone Toggles side by side instead.
const props = defineProps<ToggleGroupItemProps & {
  class?: HTMLAttributes['class']
  variant?: ToggleVariants['variant']
  size?: ToggleVariants['size']
}>()

const context = inject(toggleGroupContextKey, null)

const delegatedProps = reactiveOmit(props, 'class', 'size', 'variant')
const forwarded = useForwardProps(delegatedProps)

const variant = computed(() => context?.variant.value || props.variant)
const size = computed(() => context?.size.value || props.size)
const spacing = computed(() => context?.spacing.value ?? 0)
</script>

<template>
  <ToggleGroupItem
    v-slot="slotProps"
    data-slot="toggle-group-item"
    :data-variant="variant"
    :data-size="size"
    :data-spacing="spacing"
    v-bind="forwarded"
    :class="cn(
      toggleVariants({ variant, size }),
      'w-auto min-w-0 shrink-0 px-3 focus:z-10 focus-visible:z-10',
      'data-[spacing=0]:rounded-none data-[spacing=0]:shadow-none data-[spacing=0]:first:rounded-l-md data-[spacing=0]:last:rounded-r-md data-[spacing=0]:data-[variant=outline]:border-l-0 data-[spacing=0]:data-[variant=outline]:first:border-l',
      props.class
    )"
  >
    <slot v-bind="slotProps" />
  </ToggleGroupItem>
</template>
