<script setup lang="ts">
import type { HTMLAttributes } from 'vue'
import { LoaderCircleIcon } from '@lucide/vue'
import { cn } from 'cn'
import { t } from '../../../i18n'

const props = defineProps<{
  class?: HTMLAttributes['class']
}>()
</script>

<template>
  <LoaderCircleIcon
    data-slot="spinner"
    role="status"
    :aria-label="t('ui.loading')"
    :class="cn('size-4 animate-spin', props.class)"
  />
</template>
