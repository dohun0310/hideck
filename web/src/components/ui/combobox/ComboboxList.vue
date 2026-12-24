<script setup lang="ts">
import type { ComboboxViewportProps } from 'reka-ui'
import type { HTMLAttributes } from 'vue'
import { reactiveOmit } from '@vueuse/core'
import { cn } from 'cn'
import { ComboboxViewport, useForwardProps } from 'reka-ui'

const props = defineProps<ComboboxViewportProps & { class?: HTMLAttributes['class'] }>()
const forwarded = useForwardProps(reactiveOmit(props, 'class'))
</script>

<template>
  <ComboboxViewport
    data-slot="combobox-list"
    v-bind="forwarded"
    :class="cn('max-h-[min(--spacing(96),var(--reka-combobox-content-available-height))] scroll-py-1 overflow-y-auto p-1', props.class)"
  >
    <slot />
  </ComboboxViewport>
</template>
