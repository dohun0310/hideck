<script setup lang="ts">
import type { CheckboxGroupRootEmits, CheckboxGroupRootProps } from 'reka-ui'
import type { HTMLAttributes } from 'vue'
import { reactiveOmit } from '@vueuse/core'
import { cn } from 'cn'
import { CheckboxGroupRoot, useForwardPropsEmits } from 'reka-ui'

// v-model is the array of checked values; each child Checkbox needs a `value`.
const props = withDefaults(defineProps<CheckboxGroupRootProps & { class?: HTMLAttributes['class'] }>(), {
  modelValue: undefined,
  defaultValue: undefined,
  rovingFocus: false
})
const emits = defineEmits<CheckboxGroupRootEmits>()

const delegatedProps = reactiveOmit(props, 'class')
const forwarded = useForwardPropsEmits(delegatedProps, emits)
</script>

<template>
  <CheckboxGroupRoot
    v-slot="slotProps"
    data-slot="checkbox-group"
    v-bind="forwarded"
    :class="cn('flex flex-col gap-3', props.class)"
  >
    <slot v-bind="slotProps" />
  </CheckboxGroupRoot>
</template>
