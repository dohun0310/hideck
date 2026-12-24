<script setup lang="ts">
import type { ComboboxInputEmits, ComboboxInputProps } from 'reka-ui'
import type { HTMLAttributes } from 'vue'
import { reactiveOmit } from '@vueuse/core'
import { cn } from 'cn'
import { ComboboxInput, useForwardPropsEmits } from 'reka-ui'

const props = defineProps<ComboboxInputProps & { class?: HTMLAttributes['class'] }>()
const emits = defineEmits<ComboboxInputEmits>()

const forwarded = useForwardPropsEmits(reactiveOmit(props, 'class'), emits)
</script>

<template>
  <ComboboxInput
    data-slot="combobox-chip-input"
    v-bind="forwarded"
    :class="cn('min-w-16 flex-1 bg-transparent p-0 outline-none placeholder:text-muted-foreground disabled:cursor-not-allowed', props.class)"
  />
</template>
