<script setup lang="ts">
import type { HTMLAttributes } from 'vue'
import type { SelectOptionValue } from './utils'
import { CheckIcon } from '@lucide/vue'
import { cn } from 'cn'
import { SelectItem, SelectItemIndicator, SelectItemText } from 'reka-ui'
import { computed } from 'vue'
import { encodeSelectValue } from './utils'

const props = defineProps<{
  // string, number, boolean, or '' (rendered as a real option, e.g. "None").
  value: SelectOptionValue
  disabled?: boolean
  textValue?: string
  class?: HTMLAttributes['class']
}>()

const innerValue = computed(() => encodeSelectValue(props.value))
</script>

<template>
  <SelectItem
    data-slot="select-item"
    :value="innerValue"
    :disabled="disabled"
    :text-value="textValue"
    :class="cn(
      `relative flex w-full cursor-default items-center gap-2 rounded-sm py-1.5 pr-8 pl-2 text-sm outline-hidden select-none focus:bg-accent focus:text-accent-foreground data-[disabled]:pointer-events-none data-[disabled]:opacity-50 [&_svg]:pointer-events-none [&_svg]:shrink-0 [&_svg:not([class*='size-'])]:size-4 [&_svg:not([class*='text-'])]:text-muted-foreground *:[span]:last:flex *:[span]:last:items-center *:[span]:last:gap-2`,
      props.class
    )"
  >
    <span
      data-slot="select-item-indicator"
      class="absolute right-2 flex size-3.5 items-center justify-center"
    >
      <SelectItemIndicator>
        <CheckIcon class="size-4" />
      </SelectItemIndicator>
    </span>
    <SelectItemText>
      <slot />
    </SelectItemText>
  </SelectItem>
</template>
