<script setup lang="ts">
import type { AcceptableValue } from 'reka-ui'
import type { SelectModelValue, SelectOptionValue } from './utils'
import { SelectRoot } from 'reka-ui'
import { computed, provide } from 'vue'
import { decodeSelectValue, encodeSelectValue, isEmptySelectValue, selectKitContextKey } from './utils'

/**
 * v-model accepts string, number, boolean (and '' for an option meaning "none"), like el-select.
 * `clearValue` is what the trigger's clear button writes (Element Plus writes undefined, or [] when multiple).
 */
const props = withDefaults(defineProps<{
  modelValue?: SelectModelValue
  defaultValue?: SelectModelValue
  multiple?: boolean
  disabled?: boolean
  required?: boolean
  name?: string
  autocomplete?: string
  open?: boolean
  defaultOpen?: boolean
  by?: string | ((a: AcceptableValue, b: AcceptableValue) => boolean)
  clearValue?: SelectModelValue
}>(), {
  modelValue: undefined,
  defaultValue: undefined,
  open: undefined,
  clearValue: undefined
})

const emits = defineEmits<{
  'update:modelValue': [value: SelectModelValue]
  'update:open': [value: boolean]
  // Fires only for user changes, after update:modelValue, like el-select @change.
  change: [value: SelectModelValue]
}>()

function encode(value: SelectModelValue): AcceptableValue | AcceptableValue[] | undefined {
  if (value === undefined) return undefined
  if (Array.isArray(value)) return value.map(encodeSelectValue)
  return encodeSelectValue(value)
}

function decode(value: unknown): SelectModelValue {
  if (Array.isArray(value)) return value.map(decodeSelectValue)
  return decodeSelectValue(value)
}

const innerValue = computed(() => encode(props.modelValue))
const innerDefault = computed(() => encode(props.defaultValue))

function update(value: unknown) {
  const next = decode(value as SelectOptionValue)
  // Reka also reports a re-pick of the current option; handlers that call a device API must not run for it.
  if (next === props.modelValue) return
  emits('update:modelValue', next)
  emits('change', next)
}

provide(selectKitContextKey, {
  hasValue: computed(() => !isEmptySelectValue(props.modelValue)),
  disabled: computed(() => props.disabled),
  clear: () => {
    const next = props.clearValue !== undefined ? props.clearValue : props.multiple ? [] : undefined
    emits('update:modelValue', next)
    emits('change', next)
  }
})
</script>

<template>
  <SelectRoot
    v-slot="slotProps"
    data-slot="select"
    :model-value="innerValue"
    :default-value="innerDefault"
    :multiple="multiple"
    :disabled="disabled"
    :required="required"
    :name="name"
    :autocomplete="autocomplete"
    :open="open"
    :default-open="defaultOpen"
    :by="by"
    @update:model-value="update"
    @update:open="emits('update:open', $event)"
  >
    <slot v-bind="slotProps" />
  </SelectRoot>
</template>
