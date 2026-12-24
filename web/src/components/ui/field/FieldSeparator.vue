<script setup lang="ts">
import type { HTMLAttributes } from 'vue'
import { cn } from 'cn'

const props = defineProps<{
  class?: HTMLAttributes['class']
}>()
</script>

<template>
  <div
    data-slot="field-separator"
    :data-content="Boolean($slots.default)"
    :class="cn('relative -my-2 h-5 text-sm group-data-[variant=outline]/field-group:-mb-2', props.class)"
  >
    <div
      data-slot="separator"
      data-orientation="horizontal"
      role="none"
      class="absolute inset-0 top-1/2 h-px w-full shrink-0 bg-border"
    />
    <span
      v-if="$slots.default"
      data-slot="field-separator-content"
      class="relative mx-auto block w-fit bg-background px-2 text-muted-foreground"
    >
      <slot />
    </span>
  </div>
</template>
