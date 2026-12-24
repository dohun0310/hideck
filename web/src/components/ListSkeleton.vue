<script setup lang="ts">
import { SkeletonRows } from './ui/skeleton'

defineProps<{
  rows?: number
}>()
</script>

<template>
  <div class="ui-surface rounded-[var(--ui-radius-lg)] p-4">
    <SkeletonRows :rows="rows || 6" animated />
  </div>
</template>
