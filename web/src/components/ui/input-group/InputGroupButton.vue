<script setup lang="ts">
import type { ButtonHTMLAttributes, HTMLAttributes } from 'vue'
import type { InputGroupButtonVariants } from '.'
import type { ButtonVariants } from '../button'
import { cn } from 'cn'
import { inputGroupButtonVariants } from '.'
import { Button } from '../button'

const props = withDefaults(defineProps<{
  variant?: ButtonVariants['variant']
  size?: InputGroupButtonVariants['size']
  type?: ButtonHTMLAttributes['type']
  disabled?: boolean
  loading?: boolean
  class?: HTMLAttributes['class']
}>(), {
  variant: 'ghost',
  size: 'xs',
  type: 'button'
})
</script>

<template>
  <Button
    :type="type"
    :data-size="size"
    :variant="variant"
    :disabled="disabled"
    :loading="loading"
    :class="cn(inputGroupButtonVariants({ size }), props.class)"
  >
    <slot />
  </Button>
</template>
