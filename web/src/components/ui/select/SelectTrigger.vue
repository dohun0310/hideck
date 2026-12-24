<script setup lang="ts">
import type { SelectTriggerProps } from 'reka-ui'
import type { HTMLAttributes } from 'vue'
import { ChevronDownIcon, XIcon } from '@lucide/vue'
import { reactiveOmit } from '@vueuse/core'
import { cn } from 'cn'
import { SelectIcon, SelectTrigger, useForwardProps } from 'reka-ui'
import { computed, inject } from 'vue'
import { t } from '../../../i18n'
import { selectKitContextKey } from './utils'

const props = withDefaults(
  defineProps<SelectTriggerProps & {
    class?: HTMLAttributes['class']
    size?: 'sm' | 'default'
    // Shows an X in place of the chevron while a value is set (el-select clearable). Delete/Backspace also clear.
    clearable?: boolean
  }>(),
  { size: 'default' }
)

const delegatedProps = reactiveOmit(props, 'class', 'size', 'clearable')
const forwardedProps = useForwardProps(delegatedProps)

const kit = inject(selectKitContextKey, null)
const showClear = computed(() => !!(props.clearable && kit?.hasValue.value && !kit.disabled.value && !props.disabled))

function clear() {
  kit?.clear()
}

function onKeydown(event: KeyboardEvent) {
  if (showClear.value && (event.key === 'Delete' || event.key === 'Backspace')) {
    event.preventDefault()
    clear()
  }
}
</script>

<template>
  <SelectTrigger
    data-slot="select-trigger"
    :data-size="size"
    v-bind="forwardedProps"
    :class="cn(
      `flex w-fit items-center justify-between gap-2 rounded-md border border-input bg-transparent px-3 py-2 text-sm whitespace-nowrap transition-[color,box-shadow] outline-none focus-visible:border-ring focus-visible:ring-[3px] focus-visible:ring-ring/50 disabled:cursor-not-allowed disabled:opacity-50 aria-invalid:border-destructive aria-invalid:ring-destructive/20 data-[placeholder]:text-muted-foreground data-[size=default]:h-9 data-[size=sm]:h-8 *:data-[slot=select-value]:line-clamp-1 *:data-[slot=select-value]:flex *:data-[slot=select-value]:items-center *:data-[slot=select-value]:gap-2 dark:aria-invalid:ring-destructive/40 [&_svg]:pointer-events-none [&_svg]:shrink-0 [&_svg:not([class*='size-'])]:size-4 [&_svg:not([class*='text-'])]:text-muted-foreground`,
      props.class
    )"
    @keydown="onKeydown"
  >
    <slot />
    <!-- The clear control sits inside the trigger button, so it swallows the pointer events that would open the list. -->
    <span
      v-if="showClear"
      data-slot="select-clear"
      :title="t('ui.clear')"
      aria-hidden="true"
      class="-mr-1 flex size-5 cursor-pointer items-center justify-center rounded-sm opacity-50 hover:bg-accent hover:opacity-100"
      @pointerdown.stop.prevent="clear"
      @pointerup.stop.prevent
      @click.stop.prevent
    >
      <XIcon class="size-3.5" />
    </span>
    <SelectIcon
      v-else
      as-child
    >
      <ChevronDownIcon class="size-4 opacity-50" />
    </SelectIcon>
  </SelectTrigger>
</template>
