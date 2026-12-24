<script setup lang="ts">
import type { CalendarRootEmits, CalendarRootProps } from 'reka-ui'
import type { HTMLAttributes } from 'vue'
import { ChevronLeftIcon, ChevronRightIcon } from '@lucide/vue'
import { reactiveOmit } from '@vueuse/core'
import { cn } from 'cn'
import {
  CalendarCell,
  CalendarCellTrigger,
  CalendarGrid,
  CalendarGridBody,
  CalendarGridHead,
  CalendarGridRow,
  CalendarHeadCell,
  CalendarHeader,
  CalendarHeading,
  CalendarNext,
  CalendarPrev,
  CalendarRoot,
  useForwardPropsEmits
} from 'reka-ui'
import { computed } from 'vue'
import { currentIntlLocale, t } from '../../../i18n'
import { buttonVariants } from '../button'

/**
 * Month grid in the d3h1 (react-day-picker) look. Values are @internationalized/date DateValue objects;
 * DatePicker wraps this with a 'YYYY-MM-DD' string model. The locale follows the app language unless given.
 */
const props = withDefaults(defineProps<CalendarRootProps & { class?: HTMLAttributes['class'] }>(), {
  modelValue: undefined,
  placeholder: undefined,
  weekdayFormat: 'short',
  fixedWeeks: false
})
const emits = defineEmits<CalendarRootEmits>()

const delegatedProps = reactiveOmit(props, 'class', 'locale')
const forwarded = useForwardPropsEmits(delegatedProps, emits)

// currentIntlLocale() reads the app locale ref, so this recomputes when the language changes.
const intlLocale = computed(() => props.locale ?? currentIntlLocale())

const navButton = cn(
  buttonVariants({ variant: 'ghost' }),
  'pointer-events-auto size-(--cell-size) p-0 select-none aria-disabled:opacity-50 data-[disabled]:opacity-50'
)
</script>

<template>
  <CalendarRoot
    v-slot="{ grid, weekDays }"
    data-slot="calendar"
    v-bind="forwarded"
    :locale="intlLocale"
    :class="cn(
      'group/calendar w-fit bg-background p-3 [--cell-size:--spacing(8)] [[data-slot=card-content]_&]:bg-transparent [[data-slot=popover-content]_&]:bg-transparent',
      props.class
    )"
  >
    <div class="relative flex flex-col gap-4">
      <CalendarHeader class="relative flex h-(--cell-size) w-full items-center justify-center px-(--cell-size)">
        <CalendarHeading
          data-slot="calendar-heading"
          class="text-sm font-medium select-none"
        />
        <nav class="pointer-events-none absolute inset-x-0 top-0 flex w-full items-center justify-between gap-1">
          <CalendarPrev
            data-slot="calendar-prev-button"
            :aria-label="t('ui.previousMonth')"
            :class="navButton"
          >
            <ChevronLeftIcon class="size-4" />
          </CalendarPrev>
          <CalendarNext
            data-slot="calendar-next-button"
            :aria-label="t('ui.nextMonth')"
            :class="navButton"
          >
            <ChevronRightIcon class="size-4" />
          </CalendarNext>
        </nav>
      </CalendarHeader>

      <CalendarGrid
        v-for="month in grid"
        :key="month.value.toString()"
        class="w-full border-collapse"
      >
        <CalendarGridHead class="block w-full">
          <CalendarGridRow class="flex">
            <CalendarHeadCell
              v-for="day in weekDays"
              :key="day"
              class="flex-1 rounded-md text-[0.8rem] font-normal text-muted-foreground select-none"
            >
              {{ day }}
            </CalendarHeadCell>
          </CalendarGridRow>
        </CalendarGridHead>
        <CalendarGridBody class="block w-full">
          <CalendarGridRow
            v-for="(weekDates, index) in month.rows"
            :key="`week-${index}`"
            class="mt-2 flex w-full first:mt-0"
          >
            <CalendarCell
              v-for="weekDate in weekDates"
              :key="weekDate.toString()"
              :date="weekDate"
              data-slot="calendar-day"
              class="group/day relative aspect-square h-full w-full p-0 text-center select-none focus-within:relative focus-within:z-10"
            >
              <CalendarCellTrigger
                :day="weekDate"
                :month="month.value"
                data-slot="calendar-day-button"
                :class="cn(
                  buttonVariants({ variant: 'ghost', size: 'icon' }),
                  'flex aspect-square size-auto w-full min-w-(--cell-size) flex-col gap-1 leading-none font-normal focus-visible:relative focus-visible:z-10 dark:hover:text-accent-foreground',
                  '[&[data-today]:not([data-selected])]:bg-accent [&[data-today]:not([data-selected])]:text-accent-foreground',
                  'data-[selected]:bg-primary data-[selected]:text-primary-foreground data-[selected]:hover:bg-primary data-[selected]:hover:text-primary-foreground',
                  'data-[outside-view]:text-muted-foreground data-[outside-view]:aria-selected:text-muted-foreground',
                  'data-[disabled]:pointer-events-none data-[disabled]:text-muted-foreground data-[disabled]:opacity-50',
                  'data-[unavailable]:text-muted-foreground data-[unavailable]:line-through'
                )"
              />
            </CalendarCell>
          </CalendarGridRow>
        </CalendarGridBody>
      </CalendarGrid>
    </div>
  </CalendarRoot>
</template>
