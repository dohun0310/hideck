<script setup lang="ts">
import { RefreshCwIcon } from '@lucide/vue'
import { t } from '../i18n'
import { Button } from './ui/button'

defineProps<{
  loading?: boolean
  disabled?: boolean
}>()

defineEmits<{
  (e: 'click'): void
}>()
</script>

<template>
  <Button variant="outline" :loading="loading" :disabled="disabled" @click="$emit('click')">
    <RefreshCwIcon v-if="!loading" class="size-4" aria-hidden="true" />
    {{ t('common.refresh') }}
  </Button>
</template>
