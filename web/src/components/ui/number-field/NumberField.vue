<script setup lang="ts">
import type { HTMLAttributes } from 'vue'
import type { NumberFieldVariants } from '.'
import { nextTick, ref, useAttrs } from 'vue'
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
}>(), {
  step: 1,
  stepSnapping: true,
  controls: true,
  size: 'default',
  formatOptions: () => ({ useGrouping: false }),
  disableWheelChange: true
})

const model = defineModel<number | undefined>()
const attrs = useAttrs()
const rootKey = ref(0)
const contentRef = ref<InstanceType<typeof NumberFieldContent>>()

// An emptied field goes back to its last value: writing min instead could silently save
// a 1-day retention or port 1.
function update(value: number | undefined) {
  if (value !== undefined && value !== model.value) model.value = value
  else if (model.value !== undefined && inputElement()?.value === '') void showValueAgain()
}

// Reka leaves the text box blank while the model stays the same, so remount the field.
async function showValueAgain() {
  const hadFocus = inputElement() === document.activeElement
  rootKey.value += 1
  await nextTick()
  if (hadFocus) inputElement()?.focus()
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
    :starting-value="model"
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
