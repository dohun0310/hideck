<script setup lang="ts">
import type { PrimitiveProps } from 'reka-ui'
import type { ButtonHTMLAttributes, HTMLAttributes } from 'vue'
import type { ButtonVariants } from '.'
import { computed } from 'vue'
import { cn } from 'cn'
import { Primitive } from 'reka-ui'
import { buttonVariants } from '.'
import { Spinner } from '../spinner'

interface Props extends PrimitiveProps {
  variant?: ButtonVariants['variant']
  size?: ButtonVariants['size']
  class?: HTMLAttributes['class']
  // A plain button never submits a form by accident; pass type="submit" explicitly.
  type?: ButtonHTMLAttributes['type']
  disabled?: boolean
  // Shows a spinner in place of a leading icon and blocks clicks until the work ends.
  loading?: boolean
}

const props = withDefaults(defineProps<Props>(), {
  as: 'button',
  type: 'button'
})

const isNativeButton = computed(() => props.as === 'button' && !props.asChild)
const blocked = computed(() => props.disabled || props.loading)
</script>

<template>
  <Primitive
    data-slot="button"
    :data-variant="variant"
    :data-size="size"
    :as="as"
    :as-child="asChild"
    :type="isNativeButton ? type : undefined"
    :disabled="isNativeButton ? blocked : undefined"
    :aria-disabled="!isNativeButton && blocked ? true : undefined"
    :aria-busy="loading || undefined"
    :class="cn(buttonVariants({ variant, size }), props.class)"
  >
    <Spinner v-if="loading" />
    <slot />
  </Primitive>
</template>
