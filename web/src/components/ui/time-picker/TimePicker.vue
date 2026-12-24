<script setup lang="ts">
import type { HTMLAttributes } from 'vue'
import { ClockIcon } from '@lucide/vue'
import { cn } from 'cn'
import { computed, ref } from 'vue'
import { t } from '../../../i18n'
import { Popover, PopoverContent, PopoverTrigger } from '../popover'
import TimePickerColumn from './TimePickerColumn.vue'

/**
 * Picks an "HH:MM" value from hour and minute lists (el-time-picker with format/value-format HH:mm).
 * Picking a minute closes the popover; changing only the hour keeps it open so the minute can follow.
 * Attributes such as id, aria-label and aria-invalid go to the trigger button.
 */
defineOptions({
  inheritAttrs: false
})

const props = withDefaults(defineProps<{
  // "HH:MM", or '' for no value. Anything else is treated as no value.
  modelValue?: string
  name?: string
  placeholder?: string
  minuteStep?: number
  disabled?: boolean
  class?: HTMLAttributes['class']
}>(), {
  modelValue: '',
  minuteStep: 5
})

const emits = defineEmits<{
  'update:modelValue': [value: string]
  // Fires after a user change, like el-time-picker @change.
  change: [value: string]
}>()

const pad = (value: number) => String(value).padStart(2, '0')
const hours = Array.from({ length: 24 }, (_, hour) => pad(hour))

const minutes = computed(() => {
  const safeStep = Math.min(Math.max(Math.floor(props.minuteStep) || 1, 1), 60)
  return Array.from({ length: Math.ceil(60 / safeStep) }, (_, index) => pad(index * safeStep))
})

const parts = computed<[string, string] | null>(() => {
  const match = /^([01]\d|2[0-3]):([0-5]\d)$/.exec(props.modelValue ?? '')
  return match ? [match[1]!, match[2]!] : null
})

const open = ref(false)
const body = ref<HTMLElement | null>(null)

function setValue(next: string) {
  emits('update:modelValue', next)
  emits('change', next)
}

function selectHour(hour: string) {
  setValue(`${hour}:${parts.value?.[1] ?? '00'}`)
}

function selectMinute(minute: string) {
  setValue(`${parts.value?.[0] ?? '00'}:${minute}`)
  open.value = false
}

function clear() {
  setValue('')
  open.value = false
}

// Centre the picked hour and minute inside their own lists only, so the page does not scroll, then start
// focus on the picked item or on the first hour.
function onOpenAutoFocus(event: Event) {
  event.preventDefault()
  const content = body.value
  if (!content) return
  content.querySelectorAll<HTMLElement>('[data-slot=time-picker-column] [data-state=on]').forEach((item) => {
    const column = item.parentElement
    if (!column) return
    column.scrollTop = item.offsetTop - (column.clientHeight - item.offsetHeight) / 2
  })
  const start = content.querySelector<HTMLElement>('[data-state=on]')
    ?? content.querySelector<HTMLElement>('[data-slot=toggle-group-item]')
  start?.focus({ preventScroll: true })
}
</script>

<template>
  <Popover v-model:open="open">
    <PopoverTrigger as-child>
      <button
        v-bind="$attrs"
        type="button"
        data-slot="time-picker"
        :data-placeholder="parts ? undefined : ''"
        :disabled="disabled"
        :class="cn(
          'flex h-9 w-fit min-w-32 cursor-pointer items-center justify-between gap-2 rounded-md border border-input bg-transparent px-3 py-2 text-sm whitespace-nowrap tabular-nums transition-[color,box-shadow] outline-none focus-visible:border-ring focus-visible:ring-[3px] focus-visible:ring-ring/50 disabled:cursor-not-allowed disabled:opacity-50 aria-invalid:border-destructive aria-invalid:ring-destructive/20 data-[placeholder]:text-muted-foreground dark:aria-invalid:ring-destructive/40',
          props.class
        )"
      >
        <span data-slot="time-picker-value">
          {{ parts ? `${parts[0]}:${parts[1]}` : (placeholder ?? t('ui.selectTime')) }}
        </span>
        <ClockIcon
          aria-hidden="true"
          class="pointer-events-none size-4 shrink-0 text-muted-foreground"
        />
      </button>
    </PopoverTrigger>
    <input
      v-if="name"
      type="hidden"
      :name="name"
      :value="parts ? modelValue : ''"
    >
    <PopoverContent
      align="start"
      class="flex w-auto flex-col gap-1 p-1"
      @open-auto-focus="onOpenAutoFocus"
    >
      <div
        ref="body"
        class="contents"
      >
        <div class="flex">
          <TimePickerColumn
            :label="t('ui.hour')"
            :item-label="(item: string) => t('ui.hourOption', { value: item })"
            :items="hours"
            :value="parts?.[0] ?? ''"
            @select="selectHour"
          />
          <TimePickerColumn
            :label="t('ui.minute')"
            :item-label="(item: string) => t('ui.minuteOption', { value: item })"
            :items="minutes"
            :value="parts?.[1] ?? ''"
            @select="selectMinute"
          />
        </div>
        <button
          v-if="parts"
          type="button"
          data-slot="time-picker-clear"
          class="mx-1 mb-1 h-8 cursor-pointer rounded-md text-sm text-muted-foreground outline-none hover:bg-accent hover:text-accent-foreground focus-visible:ring-[3px] focus-visible:ring-ring/50"
          @click="clear"
        >
          {{ t('ui.clear') }}
        </button>
      </div>
    </PopoverContent>
  </Popover>
</template>
