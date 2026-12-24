<script setup lang="ts">
import type { RadioGroupRootEmits, RadioGroupRootProps } from 'reka-ui'
import type { HTMLAttributes } from 'vue'
import { reactiveOmit } from '@vueuse/core'
import { cn } from 'cn'
import { RadioGroupRoot, useForwardPropsEmits } from 'reka-ui'

const props = withDefaults(defineProps<RadioGroupRootProps & { class?: HTMLAttributes['class'] }>(), {
  modelValue: undefined,
  defaultValue: undefined
})
const emits = defineEmits<RadioGroupRootEmits>()

const delegatedProps = reactiveOmit(props, 'class')
const forwarded = useForwardPropsEmits(delegatedProps, emits)
</script>

<template>
  <RadioGroupRoot
    v-slot="slotProps"
    data-slot="radio-group"
    v-bind="forwarded"
    :class="cn('grid gap-3', props.class)"
  >
    <slot v-bind="slotProps" />
  </RadioGroupRoot>
</template>
