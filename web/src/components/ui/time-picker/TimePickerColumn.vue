<script setup lang="ts">
import type { AcceptableValue } from 'reka-ui'
import { cva } from 'class-variance-authority'
import { cn } from 'cn'
import { ToggleGroupItem, ToggleGroupRoot } from 'reka-ui'

// Uses reka-ui directly with the d3h1 toggle and toggle-group classes (size sm, spacing 1).
const props = defineProps<{
  label: string
  itemLabel: (item: string) => string
  items: string[]
  value: string
}>()

const emits = defineEmits<{ select: [item: string] }>()

const toggleVariants = cva(
  "inline-flex cursor-pointer touch-manipulation items-center justify-center gap-2 rounded-md text-sm font-medium whitespace-nowrap transition-[color,box-shadow] outline-none hover:bg-muted hover:text-muted-foreground focus-visible:border-ring focus-visible:ring-[3px] focus-visible:ring-ring/50 disabled:pointer-events-none disabled:opacity-50 aria-invalid:border-destructive aria-invalid:ring-destructive/20 data-[state=on]:bg-primary data-[state=on]:text-primary-foreground dark:aria-invalid:ring-destructive/40 [&_svg]:pointer-events-none [&_svg]:shrink-0 [&_svg:not([class*='size-'])]:size-4",
  {
    variants: {
      size: {
        sm: 'h-8 min-w-8 px-1.5'
      }
    }
  }
)

const itemClass = cn(
  'bg-transparent',
  toggleVariants({ size: 'sm' }),
  'w-auto min-w-0 shrink-0 px-3 focus:z-10 focus-visible:z-10',
  'w-12 shrink-0 justify-center tabular-nums'
)

// Picking the selected item again would clear a single toggle group, so empty values are ignored.
function onUpdate(next: AcceptableValue | AcceptableValue[] | undefined) {
  if (typeof next === 'string' && next) emits('select', next)
}
</script>

<template>
  <!-- The p-1 padding keeps the 3px focus ring from being clipped by the scrolling list. -->
  <ToggleGroupRoot
    type="single"
    orientation="vertical"
    :aria-label="props.label"
    :model-value="props.value"
    data-slot="time-picker-column"
    data-spacing="1"
    data-size="sm"
    style="--gap: 1"
    class="group/toggle-group relative flex max-h-56 w-fit flex-col items-stretch gap-[--spacing(var(--gap))] overflow-y-auto overscroll-contain rounded-md p-1"
    @update:model-value="onUpdate"
  >
    <ToggleGroupItem
      v-for="item in props.items"
      :key="item"
      :value="item"
      :aria-label="props.itemLabel(item)"
      data-slot="toggle-group-item"
      data-spacing="1"
      data-size="sm"
      :class="itemClass"
    >
      {{ item }}
    </ToggleGroupItem>
  </ToggleGroupRoot>
</template>
