<script setup lang="ts">
import type { DateValue } from '@internationalized/date'
import type { HTMLAttributes } from 'vue'
import { parseDate } from '@internationalized/date'
import { CalendarIcon } from '@lucide/vue'
import { cn } from 'cn'
import { computed, ref } from 'vue'
import { t } from '../../../i18n'
import { Calendar } from '../calendar'
import { Popover, PopoverContent, PopoverTrigger } from '../popover'

/**
 * Picks a calendar date as a 'YYYY-MM-DD' string (el-date-picker type="date" value-format="YYYY-MM-DD").
 * The trigger shows the same ISO text. Picking a day closes the popover and returns focus to the trigger.
 * Attributes such as id, aria-label and aria-invalid go to the trigger button.
 */
defineOptions({
  inheritAttrs: false
})

const props = defineProps<{
  // 'YYYY-MM-DD', or '' for no value. Anything unparsable is treated as no value.
  modelValue?: string | null
  name?: string
  placeholder?: string
  // Inclusive bounds as 'YYYY-MM-DD'.
  min?: string
  max?: string
  disabled?: boolean
  clearable?: boolean
  class?: HTMLAttributes['class']
}>()

const emits = defineEmits<{
  'update:modelValue': [value: string]
  // Fires after a user change, like el-date-picker @change.
  change: [value: string]
}>()

function toDate(value: string | null | undefined): DateValue | undefined {
  if (!value || !/^\d{4}-\d{2}-\d{2}$/.test(value)) return undefined
  try {
    return parseDate(value)
  } catch {
    return undefined
  }
}

const open = ref(false)
const date = computed(() => toDate(props.modelValue))
const minValue = computed(() => toDate(props.min))
const maxValue = computed(() => toDate(props.max))

function setValue(next: string) {
  emits('update:modelValue', next)
  emits('change', next)
}

function onSelect(value: DateValue | undefined) {
  // Picking the selected day again would clear it; keep the value as el-date-picker does.
  if (!value) {
    open.value = false
    return
  }
  setValue(value.toString())
  open.value = false
}

function clear() {
  setValue('')
  open.value = false
}
</script>

<template>
  <Popover v-model:open="open">
    <PopoverTrigger as-child>
      <button
        v-bind="$attrs"
        type="button"
        data-slot="date-picker"
        :data-placeholder="date ? undefined : ''"
        :disabled="disabled"
        :class="cn(
          'flex h-9 w-fit min-w-36 cursor-pointer items-center justify-between gap-2 rounded-md border border-input bg-transparent px-3 py-2 text-sm whitespace-nowrap tabular-nums transition-[color,box-shadow] outline-none focus-visible:border-ring focus-visible:ring-[3px] focus-visible:ring-ring/50 disabled:cursor-not-allowed disabled:opacity-50 aria-invalid:border-destructive aria-invalid:ring-destructive/20 data-[placeholder]:text-muted-foreground dark:aria-invalid:ring-destructive/40',
          props.class
        )"
      >
        <span data-slot="date-picker-value">
          {{ date ? date.toString() : (placeholder ?? t('ui.selectDate')) }}
        </span>
        <CalendarIcon
          aria-hidden="true"
          class="pointer-events-none size-4 shrink-0 text-muted-foreground"
        />
      </button>
    </PopoverTrigger>
    <input
      v-if="name"
      type="hidden"
      :name="name"
      :value="date ? date.toString() : ''"
    >
    <PopoverContent
      align="start"
      class="flex w-auto flex-col gap-1 p-0"
    >
      <Calendar
        :model-value="date"
        :default-placeholder="date"
        :min-value="minValue"
        :max-value="maxValue"
        initial-focus
        @update:model-value="onSelect"
      />
      <button
        v-if="clearable && date"
        type="button"
        data-slot="date-picker-clear"
        class="mx-2 mb-2 h-8 cursor-pointer rounded-md text-sm text-muted-foreground outline-none hover:bg-accent hover:text-accent-foreground focus-visible:ring-[3px] focus-visible:ring-ring/50"
        @click="clear"
      >
        {{ t('ui.clear') }}
      </button>
    </PopoverContent>
  </Popover>
</template>
