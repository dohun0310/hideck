<script setup lang="ts">
import type { HTMLAttributes } from 'vue'
import { cn } from 'cn'
import { computed } from 'vue'
import { ProgressIndicator, ProgressRoot } from 'reka-ui'

const props = withDefaults(defineProps<{
  // Percentage 0 to 100 (el-progress percentage). null renders an indeterminate bar.
  value?: number | null
  max?: number
  // el-progress status colors the bar.
  status?: 'success' | 'exception' | 'warning'
  // Diagonal stripes (el-progress striped); `animated` moves them (striped-flow).
  striped?: boolean
  animated?: boolean
  class?: HTMLAttributes['class']
  indicatorClass?: HTMLAttributes['class']
}>(), {
  value: 0,
  max: 100,
  striped: false,
  animated: false
})

const percent = computed(() => {
  if (props.value == null) return 0
  return Math.min(100, Math.max(0, (props.value / props.max) * 100))
})
</script>

<template>
  <ProgressRoot
    data-slot="progress"
    :model-value="value"
    :max="max"
    :class="cn('relative h-2 w-full overflow-hidden rounded-full bg-primary/20', props.class)"
  >
    <ProgressIndicator
      data-slot="progress-indicator"
      :data-status="status"
      :class="cn(
        'h-full w-full flex-1 bg-primary transition-all',
        status === 'success' && 'bg-green-600 dark:bg-green-500',
        status === 'exception' && 'bg-destructive',
        status === 'warning' && 'bg-orange-500',
        striped && 'ui-progress-striped',
        striped && animated && 'ui-progress-striped-flow',
        props.indicatorClass
      )"
      :style="{ transform: `translateX(-${100 - percent}%)` }"
    />
  </ProgressRoot>
</template>

<style>
.ui-progress-striped {
  /* Stripes use the foreground of the bar color so they show in light and dark themes. */
  --ui-progress-stripe: color-mix(in oklab, var(--primary-foreground) 25%, transparent);
  background-image: linear-gradient(
    45deg,
    var(--ui-progress-stripe) 25%,
    transparent 25%,
    transparent 50%,
    var(--ui-progress-stripe) 50%,
    var(--ui-progress-stripe) 75%,
    transparent 75%,
    transparent
  );
  background-size: 1rem 1rem;
}

.ui-progress-striped-flow {
  animation: ui-progress-stripes 1s linear infinite;
}

@keyframes ui-progress-stripes {
  from {
    background-position: 1rem 0;
  }

  to {
    background-position: 0 0;
  }
}

@media (prefers-reduced-motion: reduce) {
  .ui-progress-striped-flow {
    animation: none;
  }
}
</style>
