<script setup lang="ts">
import type { HTMLAttributes } from 'vue'
import type { NumberFieldVariants } from '.'
import { computed, ref, useAttrs } from 'vue'
import NumberFieldContent from './NumberFieldContent.vue'
import NumberFieldDecrement from './NumberFieldDecrement.vue'
import NumberFieldIncrement from './NumberFieldIncrement.vue'
import NumberFieldInput from './NumberFieldInput.vue'
import NumberFieldRoot from './NumberFieldRoot.vue'

// Ready-made replacement for el-input-number: [-] value [+] inside one Input-styled frame.
// Attributes (id, placeholder, aria-*, listeners) go to the input; class goes to the frame.
defineOptions({ inheritAttrs: false })

const props = withDefaults(defineProps<{
  class?: HTMLAttributes['class']
  inputClass?: HTMLAttributes['class']
  min?: number
  max?: number
  step?: number
  stepSnapping?: boolean
  disabled?: boolean
  readonly?: boolean
  // Hides the -/+ buttons; arrow keys, Page Up/Down and Home/End still work.
  controls?: boolean
  size?: NumberFieldVariants['size']
  formatOptions?: Intl.NumberFormatOptions
  locale?: string
  name?: string
  required?: boolean
  disableWheelChange?: boolean
  // Value committed when the user empties the field: 'min' (min, or 0 without min), 'max', a number,
  // or null to leave the model undefined.
  valueOnClear?: 'min' | 'max' | number | null
}>(), {
  step: 1,
  stepSnapping: true,
  controls: true,
  size: 'default',
  formatOptions: () => ({ useGrouping: false }),
  disableWheelChange: true,
  valueOnClear: 'min'
})

const model = defineModel<number | undefined>()
const attrs = useAttrs()
const rootKey = ref(0)
const contentRef = ref<InstanceType<typeof NumberFieldContent>>()

const clearValue = computed<number | undefined>(() => {
  if (props.valueOnClear === null) return undefined
  if (props.valueOnClear === 'max') return props.max ?? props.min ?? 0
  if (props.valueOnClear === 'min') return props.min ?? 0
  return props.valueOnClear
})

function update(value: number | undefined) {
  if (value !== undefined || clearValue.value === undefined) {
    model.value = value
    return
  }
  // Reka clears the text box on an empty commit; when the fallback equals the current value the model
  // does not change, so remount the field to show the number again.
  if (model.value === clearValue.value) rootKey.value += 1
  model.value = clearValue.value
}

function inputElement(): HTMLInputElement | null {
  // The Reka root can render a fragment (with a hidden form input), so query from the frame element.
  const frame = (contentRef.value as { $el?: unknown } | undefined)?.$el
  return frame instanceof Element ? frame.querySelector('input') : null
}

defineExpose({
  focus: (options?: FocusOptions) => inputElement()?.focus(options),
  blur: () => inputElement()?.blur(),
  select: () => inputElement()?.select()
})
</script>

<template>
  <NumberFieldRoot
    :key="rootKey"
    :model-value="model"
    :min="min"
    :max="max"
    :step="step"
    :step-snapping="stepSnapping"
    :disabled="disabled"
    :readonly="readonly"
    :format-options="formatOptions"
    :locale="locale"
    :name="name"
    :required="required"
    :disable-wheel-change="disableWheelChange"
    :class="props.class"
    @update:model-value="update"
  >
    <NumberFieldContent ref="contentRef" :size="size">
      <NumberFieldDecrement v-if="controls" class="rounded-l-[calc(var(--radius)-1px)]" />
      <NumberFieldInput v-bind="attrs" :class="inputClass" />
      <NumberFieldIncrement v-if="controls" class="rounded-r-[calc(var(--radius)-1px)]" />
    </NumberFieldContent>
  </NumberFieldRoot>
</template>
