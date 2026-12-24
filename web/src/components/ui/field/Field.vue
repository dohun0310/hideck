<script setup lang="ts">
import type { HTMLAttributes } from 'vue'
import type { FieldVariants } from '.'
import { cn } from 'cn'
import { fieldVariants } from '.'

const props = withDefaults(defineProps<{
  class?: HTMLAttributes['class']
  orientation?: FieldVariants['orientation']
  // Paints label and description in the destructive color; also set aria-invalid on the control.
  invalid?: boolean
  disabled?: boolean
}>(), {
  orientation: 'vertical'
})
</script>

<template>
  <div
    role="group"
    data-slot="field"
    :data-orientation="orientation"
    :data-invalid="invalid ? 'true' : undefined"
    :data-disabled="disabled ? 'true' : undefined"
    :class="cn(fieldVariants({ orientation }), props.class)"
  >
    <slot />
  </div>
</template>
