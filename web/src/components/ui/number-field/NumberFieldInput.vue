<script setup lang="ts">
import type { NumberFieldInputProps } from 'reka-ui'
import type { HTMLAttributes } from 'vue'
import { reactiveOmit } from '@vueuse/core'
import { cn } from 'cn'
import { NumberFieldInput } from 'reka-ui'

const props = defineProps<NumberFieldInputProps & { class?: HTMLAttributes['class'] }>()
const delegatedProps = reactiveOmit(props, 'class')
</script>

<template>
  <NumberFieldInput
    data-slot="number-field-input"
    v-bind="delegatedProps"
    :class="cn(
      'h-full w-full min-w-0 flex-1 bg-transparent px-3 py-1 text-center text-base tabular-nums outline-none selection:bg-primary selection:text-primary-foreground placeholder:text-muted-foreground disabled:cursor-not-allowed md:text-sm',
      props.class
    )"
  />
</template>
