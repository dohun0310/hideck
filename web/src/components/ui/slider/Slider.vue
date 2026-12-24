<script setup lang="ts">
import type { HTMLAttributes } from 'vue'
import { computed, useAttrs } from 'vue'
import { cn } from 'cn'
import { SliderRange, SliderRoot, SliderThumb, SliderTrack } from 'reka-ui'

// Single-value slider: v-model is a number (Reka works with an array internally).
// aria-label and aria-labelledby name the thumb, which is the focusable slider element.
defineOptions({ inheritAttrs: false })

const props = withDefaults(defineProps<{
  class?: HTMLAttributes['class']
  min?: number
  max?: number
  step?: number
  disabled?: boolean
  orientation?: 'horizontal' | 'vertical'
  inverted?: boolean
  name?: string
}>(), {
  min: 0,
  max: 100,
  step: 1,
  orientation: 'horizontal'
})

const emit = defineEmits<{
  // Fires once when a drag or key press ends, like el-slider @change.
  commit: [value: number]
}>()

const model = defineModel<number | undefined>()
const attrs = useAttrs()

const rootValue = computed(() => [model.value ?? props.min])
const thumbAttrs = computed(() => ({
  'aria-label': attrs['aria-label'] as string | undefined,
  'aria-labelledby': attrs['aria-labelledby'] as string | undefined
}))
const rootAttrs = computed(() => {
  const rest = { ...attrs }
  delete rest['aria-label']
  delete rest['aria-labelledby']
  return rest
})

function update(value: number[] | undefined) {
  if (value?.length) model.value = value[0]
}

function commit(value: number[]) {
  if (value.length) emit('commit', value[0])
}
</script>

<template>
  <SliderRoot
    data-slot="slider"
    v-bind="rootAttrs"
    :model-value="rootValue"
    :min="min"
    :max="max"
    :step="step"
    :disabled="disabled"
    :orientation="orientation"
    :inverted="inverted"
    :name="name"
    :class="cn(
      'relative flex w-full touch-none items-center select-none data-[disabled]:opacity-50 data-[orientation=vertical]:h-full data-[orientation=vertical]:min-h-44 data-[orientation=vertical]:w-auto data-[orientation=vertical]:flex-col',
      props.class
    )"
    @update:model-value="update"
    @value-commit="commit"
  >
    <SliderTrack
      data-slot="slider-track"
      class="relative grow overflow-hidden rounded-full bg-muted data-[orientation=horizontal]:h-1.5 data-[orientation=horizontal]:w-full data-[orientation=vertical]:h-full data-[orientation=vertical]:w-1.5"
    >
      <SliderRange
        data-slot="slider-range"
        class="absolute bg-primary data-[orientation=horizontal]:h-full data-[orientation=vertical]:w-full"
      />
    </SliderTrack>
    <SliderThumb
      data-slot="slider-thumb"
      v-bind="thumbAttrs"
      class="block size-4 shrink-0 rounded-full border border-primary bg-white shadow-sm ring-ring/50 transition-[color,box-shadow] hover:ring-4 focus-visible:ring-4 focus-visible:outline-hidden disabled:pointer-events-none disabled:opacity-50"
    />
  </SliderRoot>
</template>
