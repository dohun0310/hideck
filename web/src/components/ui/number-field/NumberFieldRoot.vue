<script setup lang="ts">
import type { NumberFieldRootEmits, NumberFieldRootProps } from 'reka-ui'
import type { HTMLAttributes } from 'vue'
import { reactiveOmit } from '@vueuse/core'
import { cn } from 'cn'
import { NumberFieldRoot, useForwardPropsEmits } from 'reka-ui'

const props = withDefaults(defineProps<NumberFieldRootProps & { class?: HTMLAttributes['class'] }>(), {
  // Ports, timeouts and counts read better without thousands separators.
  formatOptions: () => ({ useGrouping: false }),
  modelValue: undefined,
  defaultValue: undefined,
  stepSnapping: true
})
const emits = defineEmits<NumberFieldRootEmits>()

const delegatedProps = reactiveOmit(props, 'class')
const forwarded = useForwardPropsEmits(delegatedProps, emits)
</script>

<template>
  <NumberFieldRoot
    v-slot="slotProps"
    data-slot="number-field"
    v-bind="forwarded"
    :class="cn('group/number-field grid w-full gap-1.5', props.class)"
  >
    <slot v-bind="slotProps" />
  </NumberFieldRoot>
</template>
