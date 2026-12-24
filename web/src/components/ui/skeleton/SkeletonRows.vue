<script setup lang="ts">
import type { HTMLAttributes } from 'vue'
import { cn } from 'cn'
import { t } from '../../../i18n'
import Skeleton from './Skeleton.vue'

// el-skeleton layout: a short title line followed by `rows` lines, the last one shorter.
const props = withDefaults(defineProps<{
  rows?: number
  animated?: boolean
  class?: HTMLAttributes['class']
}>(), {
  rows: 3,
  animated: false
})
</script>

<template>
  <div
    data-slot="skeleton-rows"
    role="status"
    :aria-label="t('ui.loading')"
    :class="cn('flex w-full flex-col gap-3', props.class)"
  >
    <Skeleton :class="cn('h-4 w-1/3', !animated && 'animate-none')" />
    <Skeleton
      v-for="row in Math.max(0, rows)"
      :key="row"
      :class="cn('h-4', row === rows ? 'w-3/5' : 'w-full', !animated && 'animate-none')"
    />
  </div>
</template>
