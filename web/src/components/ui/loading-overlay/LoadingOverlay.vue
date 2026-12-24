<script setup lang="ts">
import type { HTMLAttributes } from 'vue'
import { cn } from 'cn'
import { Spinner } from '../spinner'

const props = withDefaults(defineProps<{
  show?: boolean
  // Optional text under the spinner (el-loading-text).
  text?: string
  class?: HTMLAttributes['class']
}>(), {
  show: false
})
</script>

<template>
  <Transition
    enter-active-class="transition-opacity duration-150"
    leave-active-class="transition-opacity duration-150"
    enter-from-class="opacity-0"
    leave-to-class="opacity-0"
  >
    <div
      v-if="show"
      data-slot="loading-overlay"
      aria-busy="true"
      :class="cn('absolute inset-0 z-10 flex flex-col items-center justify-center gap-2 rounded-[inherit] bg-background/70 text-muted-foreground', props.class)"
    >
      <Spinner class="size-6" />
      <span
        v-if="text"
        class="text-sm"
      >{{ text }}</span>
      <slot />
    </div>
  </Transition>
</template>
