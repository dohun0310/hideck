<script setup lang="ts">
import type { ComboboxLabelProps } from 'reka-ui'
import type { HTMLAttributes } from 'vue'
import { reactiveOmit } from '@vueuse/core'
import { cn } from 'cn'
import { ComboboxLabel, useForwardProps } from 'reka-ui'

const props = defineProps<ComboboxLabelProps & { class?: HTMLAttributes['class'] }>()
const forwarded = useForwardProps(reactiveOmit(props, 'class'))
</script>

<template>
  <ComboboxLabel
    data-slot="combobox-label"
    v-bind="forwarded"
    :class="cn('px-2 py-1.5 text-xs text-muted-foreground pointer-coarse:px-3 pointer-coarse:py-2 pointer-coarse:text-sm', props.class)"
  >
    <slot />
  </ComboboxLabel>
</template>
