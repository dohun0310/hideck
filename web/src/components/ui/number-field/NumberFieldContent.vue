<script setup lang="ts">
import type { HTMLAttributes } from 'vue'
import type { NumberFieldVariants } from '.'
import { cn } from 'cn'
import { numberFieldContentVariants } from '.'

const props = defineProps<{
  class?: HTMLAttributes['class']
  size?: NumberFieldVariants['size']
}>()
</script>

<template>
  <div
    data-slot="number-field-content"
    :data-size="size ?? 'default'"
    :class="cn(numberFieldContentVariants({ size }), props.class)"
  >
    <slot />
  </div>
</template>
