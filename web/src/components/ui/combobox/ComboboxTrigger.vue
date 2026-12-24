<script setup lang="ts">
import type { ComboboxTriggerProps } from 'reka-ui'
import type { HTMLAttributes } from 'vue'
import { ChevronDownIcon } from '@lucide/vue'
import { reactiveOmit } from '@vueuse/core'
import { cn } from 'cn'
import { ComboboxTrigger, useForwardProps } from 'reka-ui'
import { buttonVariants } from '../button'

const props = defineProps<ComboboxTriggerProps & { class?: HTMLAttributes['class'] }>()
const forwarded = useForwardProps(reactiveOmit(props, 'class'))
</script>

<template>
  <ComboboxTrigger
    data-slot="combobox-trigger"
    v-bind="forwarded"
    :class="cn(buttonVariants({ variant: 'ghost', size: 'icon-xs' }), 'mr-1.5 shrink-0 hover:bg-transparent', props.class)"
  >
    <slot>
      <ChevronDownIcon
        data-slot="combobox-trigger-icon"
        class="pointer-events-none size-4 text-muted-foreground"
      />
    </slot>
  </ComboboxTrigger>
</template>
