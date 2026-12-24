<script setup lang="ts">
import type { HTMLAttributes } from 'vue'
import type { InputGroupVariants } from '.'
import { cn } from 'cn'
import { inputGroupAddonVariants } from '.'

const props = withDefaults(defineProps<{
  align?: InputGroupVariants['align']
  class?: HTMLAttributes['class']
}>(), {
  align: 'inline-start'
})

// Clicking the addon area (an icon or text) focuses the control, but buttons keep their own click.
function focusControl(event: MouseEvent) {
  const target = event.target as HTMLElement | null
  if (target?.closest('button')) return
  const group = (event.currentTarget as HTMLElement | null)?.parentElement
  group?.querySelector<HTMLElement>('input, textarea')?.focus()
}
</script>

<template>
  <div
    role="group"
    data-slot="input-group-addon"
    :data-align="props.align"
    :class="cn(inputGroupAddonVariants({ align: props.align }), props.class)"
    @click="focusControl"
  >
    <slot />
  </div>
</template>
