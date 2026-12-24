<script setup lang="ts">
import type { SwitchRootEmits, SwitchRootProps } from 'reka-ui'
import type { HTMLAttributes } from 'vue'
import { reactiveOmit } from '@vueuse/core'
import { computed } from 'vue'
import { cn } from 'cn'
import { SwitchRoot, SwitchThumb, useForwardPropsEmits } from 'reka-ui'
import { Spinner } from '../spinner'

const props = withDefaults(defineProps<SwitchRootProps & {
  class?: HTMLAttributes['class']
  size?: 'sm' | 'default'
  // Blocks input and shows a spinner in the thumb while a change is being saved.
  loading?: boolean
}>(), {
  size: 'default',
  modelValue: undefined,
  defaultValue: undefined
})
const emits = defineEmits<SwitchRootEmits>()

const delegatedProps = reactiveOmit(props, 'class', 'size', 'loading', 'disabled')
const forwarded = useForwardPropsEmits(delegatedProps, emits)
const blocked = computed(() => props.disabled || props.loading)
</script>

<template>
  <SwitchRoot
    v-slot="slotProps"
    data-slot="switch"
    :data-size="size"
    v-bind="forwarded"
    :disabled="blocked"
    :aria-busy="loading || undefined"
    :class="cn(
      'peer group/switch inline-flex shrink-0 items-center rounded-full border border-transparent transition-all outline-none focus-visible:border-ring focus-visible:ring-[3px] focus-visible:ring-ring/50 disabled:cursor-not-allowed disabled:opacity-50 data-[size=default]:h-[1.15rem] data-[size=default]:w-8 data-[size=sm]:h-3.5 data-[size=sm]:w-6 data-[state=checked]:bg-primary data-[state=unchecked]:bg-input dark:data-[state=unchecked]:bg-input/80',
      loading && 'disabled:cursor-wait',
      props.class
    )"
  >
    <SwitchThumb
      data-slot="switch-thumb"
      class="pointer-events-none flex items-center justify-center rounded-full bg-background ring-0 transition-transform group-data-[size=default]/switch:size-4 group-data-[size=sm]/switch:size-3 data-[state=checked]:translate-x-[calc(100%-2px)] data-[state=unchecked]:translate-x-0 dark:data-[state=checked]:bg-primary-foreground dark:data-[state=unchecked]:bg-foreground"
    >
      <Spinner
        v-if="loading"
        class="text-foreground group-data-[size=default]/switch:size-3 group-data-[size=sm]/switch:size-2.5 dark:text-background"
      />
      <slot v-else name="thumb" v-bind="slotProps" />
    </SwitchThumb>
  </SwitchRoot>
</template>
