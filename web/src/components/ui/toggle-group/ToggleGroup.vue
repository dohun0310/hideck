<script setup lang="ts">
import type { AcceptableValue, PrimitiveProps } from 'reka-ui'
import type { HTMLAttributes } from 'vue'
import type { ToggleVariants } from '../toggle'
import { computed, provide, toRef } from 'vue'
import { cn } from 'cn'
import { ToggleGroupRoot } from 'reka-ui'
import { toggleGroupContextKey } from '.'

type ToggleGroupValue = AcceptableValue | AcceptableValue[]

const props = withDefaults(defineProps<PrimitiveProps & {
  class?: HTMLAttributes['class']
  type?: 'single' | 'multiple'
  defaultValue?: ToggleGroupValue
  variant?: ToggleVariants['variant']
  size?: ToggleVariants['size']
  spacing?: number
  disabled?: boolean
  // Keeps one item selected: clicking the active item of a single group (or the last active item of a
  // multiple group) does nothing. Use it for segmented controls and radio-button rows.
  required?: boolean
  rovingFocus?: boolean
  loop?: boolean
  orientation?: 'horizontal' | 'vertical'
  dir?: 'ltr' | 'rtl'
  name?: string
}>(), {
  type: 'single',
  defaultValue: undefined,
  variant: 'default',
  size: 'default',
  spacing: 0,
  rovingFocus: true,
  loop: true
})

const model = defineModel<ToggleGroupValue | undefined>({ default: undefined })
if (model.value === undefined && props.defaultValue !== undefined) model.value = props.defaultValue

provide(toggleGroupContextKey, {
  variant: toRef(props, 'variant'),
  size: toRef(props, 'size'),
  spacing: toRef(props, 'spacing')
})

const isMultiple = computed(() => props.type === 'multiple')

// Reka is always given a defined value so it stays controlled and a refused change is not kept
// in its internal state.
const rootValue = computed<ToggleGroupValue>(() => {
  if (isMultiple.value) return Array.isArray(model.value) ? model.value : []
  return model.value === undefined ? null : model.value
})

function update(value: ToggleGroupValue) {
  if (props.required) {
    if (!isMultiple.value && (value === undefined || value === null)) return
    if (isMultiple.value && Array.isArray(value) && value.length === 0) return
  }
  model.value = isMultiple.value ? value : (value ?? undefined)
}
</script>

<template>
  <ToggleGroupRoot
    v-slot="slotProps"
    data-slot="toggle-group"
    :as="as"
    :as-child="asChild"
    :type="type"
    :model-value="rootValue"
    :disabled="disabled"
    :required="required"
    :roving-focus="rovingFocus"
    :loop="loop"
    :orientation="orientation"
    :dir="dir"
    :name="name"
    :data-variant="variant"
    :data-size="size"
    :data-spacing="spacing"
    :style="{ '--gap': spacing }"
    :class="cn('group/toggle-group flex w-fit items-center gap-[--spacing(var(--gap))] rounded-md', props.class)"
    @update:model-value="update"
  >
    <slot v-bind="slotProps" />
  </ToggleGroupRoot>
</template>
