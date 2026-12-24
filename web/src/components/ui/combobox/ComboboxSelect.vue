<script setup lang="ts">
import type { AcceptableValue } from 'reka-ui'
import type { HTMLAttributes } from 'vue'
import type { ComboboxOption, ComboboxOptionGroup, ComboboxValue } from './types'
import { PlusIcon } from '@lucide/vue'
import { cn } from 'cn'
import { ComboboxRoot } from 'reka-ui'
import { computed, nextTick, ref, useAttrs } from 'vue'
import { t } from '../../../i18n'
import { Spinner } from '../spinner'
import ComboboxAnchor from './ComboboxAnchor.vue'
import ComboboxChip from './ComboboxChip.vue'
import ComboboxChips from './ComboboxChips.vue'
import ComboboxChipsInput from './ComboboxChipsInput.vue'
import ComboboxClear from './ComboboxClear.vue'
import ComboboxContent from './ComboboxContent.vue'
import ComboboxEmpty from './ComboboxEmpty.vue'
import ComboboxGroup from './ComboboxGroup.vue'
import ComboboxInput from './ComboboxInput.vue'
import ComboboxItem from './ComboboxItem.vue'
import ComboboxLabel from './ComboboxLabel.vue'
import ComboboxList from './ComboboxList.vue'
import ComboboxTrigger from './ComboboxTrigger.vue'

/**
 * Searchable select built from the Combobox parts; the drop-in for el-select with filterable,
 * allow-create, default-first-option, multiple and loading. Typing filters the options by label; the first
 * match is highlighted so Enter picks it. Attributes such as id, aria-label and aria-invalid go to the
 * text field; `class` goes to the outer box.
 */
defineOptions({
  inheritAttrs: false
})

const props = withDefaults(defineProps<{
  modelValue?: ComboboxValue | ComboboxValue[] | null
  options?: Array<ComboboxOption | ComboboxOptionGroup>
  multiple?: boolean
  // Offers an 'Add "{value}"' item for typed text that matches no option label; it yields the string.
  allowCreate?: boolean
  clearable?: boolean
  loading?: boolean
  disabled?: boolean
  placeholder?: string
  size?: 'sm' | 'default'
  // What clearing writes. Element Plus writes undefined, or [] when multiple.
  clearValue?: ComboboxValue | ComboboxValue[] | null
  class?: HTMLAttributes['class']
}>(), {
  modelValue: undefined,
  options: () => [],
  size: 'default',
  clearValue: undefined
})

const emits = defineEmits<{
  'update:modelValue': [value: ComboboxValue | ComboboxValue[] | null | undefined]
  // Fires after a user change, like el-select @change.
  change: [value: ComboboxValue | ComboboxValue[] | null | undefined]
  'update:open': [value: boolean]
}>()

defineSlots<{
  option?: (props: { option: ComboboxOption }) => unknown
  empty?: () => unknown
}>()

const attrs = useAttrs()
// A function rather than a computed: useAttrs() is not reactive, but the render that calls this re-runs.
function inputAttrs() {
  return Object.fromEntries(Object.entries(attrs).filter(([key]) => key !== 'class' && key !== 'style'))
}

const root = ref<{ highlightFirstItem?: () => void } | null>(null)
const open = ref(false)
const query = ref('')

function isGroup(entry: ComboboxOption | ComboboxOptionGroup): entry is ComboboxOptionGroup {
  return Array.isArray((entry as ComboboxOptionGroup).options)
}

function labelOf(option: ComboboxOption): string {
  return option.label ?? String(option.value)
}

// Consecutive loose options form one unlabeled section; each el-option-group becomes a labeled one.
const sections = computed(() => {
  const result: { label?: string, disabled?: boolean, options: ComboboxOption[] }[] = []
  for (const entry of props.options) {
    if (isGroup(entry)) {
      result.push({ label: entry.label, disabled: entry.disabled, options: entry.options })
    } else {
      const last = result[result.length - 1]
      if (last && last.label === undefined) last.options.push(entry)
      else result.push({ options: [entry] })
    }
  }
  return result
})

const allOptions = computed(() => sections.value.flatMap(section => section.options))

const filteredSections = computed(() => {
  const needle = query.value.trim().toLocaleLowerCase()
  if (!needle) return sections.value
  return sections.value
    .map(section => ({
      ...section,
      options: section.options.filter(option => labelOf(option).toLocaleLowerCase().includes(needle))
    }))
    .filter(section => section.options.length > 0)
})

const selectedValues = computed<ComboboxValue[]>(() => {
  const value = props.modelValue
  if (Array.isArray(value)) return value
  return value === undefined || value === null || value === '' ? [] : [value]
})

const createText = computed(() => {
  const text = query.value.trim()
  if (!props.allowCreate || !text) return ''
  if (allOptions.value.some(option => labelOf(option) === text || option.value === text)) return ''
  if (props.multiple && selectedValues.value.includes(text)) return ''
  return text
})

const hasValue = computed(() => selectedValues.value.length > 0)
const showClear = computed(() => props.clearable && hasValue.value && !props.disabled)

function displayLabel(value: unknown): string {
  if (value === undefined || value === null || value === '') return ''
  const match = allOptions.value.find(option => option.value === value)
  return match ? labelOf(match) : String(value)
}

const chips = computed(() => selectedValues.value.map(value => ({
  value,
  label: displayLabel(value),
  disabled: allOptions.value.find(option => option.value === value)?.disabled
})))

function emitValue(value: ComboboxValue | ComboboxValue[] | null | undefined) {
  emits('update:modelValue', value)
  emits('change', value)
}

function onUpdate(value: unknown) {
  emitValue(value as ComboboxValue | ComboboxValue[] | null | undefined)
}

function clearValueFn() {
  return (props.clearValue !== undefined ? props.clearValue : props.multiple ? [] : undefined) as AcceptableValue
}

function onOpen(value: boolean) {
  open.value = value
  if (!value) query.value = ''
  emits('update:open', value)
}

function onInput(event: Event) {
  query.value = (event.target as HTMLInputElement).value
  // Element Plus default-first-option: Enter takes the first visible option.
  void nextTick(() => root.value?.highlightFirstItem?.())
}

function removeChip(value: ComboboxValue) {
  emitValue(selectedValues.value.filter(item => item !== value))
}

function onChipsKeydown(event: KeyboardEvent) {
  const input = event.target as HTMLInputElement
  if (event.key !== 'Backspace' || input.value !== '' || !selectedValues.value.length) return
  const last = chips.value[chips.value.length - 1]
  if (last && !last.disabled) removeChip(last.value)
}
</script>

<template>
  <ComboboxRoot
    ref="root"
    data-slot="combobox"
    :model-value="(modelValue as AcceptableValue | AcceptableValue[] | undefined)"
    :multiple="multiple"
    :disabled="disabled"
    :open="open"
    ignore-filter
    open-on-click
    reset-model-value-on-clear
    :clear-value="clearValueFn"
    @update:model-value="onUpdate"
    @update:open="onOpen"
  >
    <ComboboxChips
      v-if="multiple"
      :class="cn(size === 'sm' && 'min-h-8 py-1', props.class)"
      :style="attrs.style"
    >
      <ComboboxChip
        v-for="chip in chips"
        :key="String(chip.value)"
        :disabled="disabled || chip.disabled"
        @remove="removeChip(chip.value)"
      >
        {{ chip.label }}
      </ComboboxChip>
      <ComboboxChipsInput
        v-bind="inputAttrs()"
        :placeholder="hasValue ? undefined : (placeholder ?? t('ui.selectPlaceholder'))"
        :disabled="disabled"
        @input="onInput"
        @keydown="onChipsKeydown"
      />
      <ComboboxClear
        v-if="showClear"
        class="mr-0"
        @click="query = ''"
      />
    </ComboboxChips>
    <ComboboxAnchor
      v-else
      :class="cn(size === 'sm' && 'h-8', props.class)"
      :style="attrs.style"
    >
      <ComboboxInput
        v-bind="inputAttrs()"
        :display-value="displayLabel"
        :placeholder="placeholder ?? t('ui.selectPlaceholder')"
        :disabled="disabled"
        @input="onInput"
      />
      <ComboboxClear
        v-if="showClear"
        @click="query = ''"
      />
      <ComboboxTrigger v-else />
    </ComboboxAnchor>

    <ComboboxContent>
      <ComboboxList>
        <div
          v-if="loading"
          data-slot="combobox-loading"
          class="flex items-center justify-center gap-2 py-2 text-sm text-muted-foreground"
        >
          <Spinner />
          {{ t('ui.loading') }}
        </div>
        <template v-else>
          <ComboboxItem
            v-if="createText"
            :value="createText"
            data-create=""
          >
            <PlusIcon />
            {{ t('ui.create', { value: createText }) }}
          </ComboboxItem>
          <template
            v-for="(section, index) in filteredSections"
            :key="section.label ?? `loose-${index}`"
          >
            <ComboboxGroup v-if="section.label !== undefined">
              <ComboboxLabel>{{ section.label }}</ComboboxLabel>
              <ComboboxItem
                v-for="option in section.options"
                :key="String(option.value)"
                :value="option.value"
                :text-value="labelOf(option)"
                :disabled="section.disabled || option.disabled"
              >
                <slot
                  name="option"
                  :option="option"
                >
                  {{ labelOf(option) }}
                </slot>
              </ComboboxItem>
            </ComboboxGroup>
            <template v-else>
              <ComboboxItem
                v-for="option in section.options"
                :key="String(option.value)"
                :value="option.value"
                :text-value="labelOf(option)"
                :disabled="option.disabled"
              >
                <slot
                  name="option"
                  :option="option"
                >
                  {{ labelOf(option) }}
                </slot>
              </ComboboxItem>
            </template>
          </template>
          <ComboboxEmpty>
            <slot name="empty">
              {{ query ? t('ui.noResults') : t('ui.noData') }}
            </slot>
          </ComboboxEmpty>
        </template>
      </ComboboxList>
    </ComboboxContent>
  </ComboboxRoot>
</template>
