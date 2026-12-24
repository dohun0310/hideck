<script setup lang="ts">
import { t } from '../i18n'
import { SkeletonRows } from './ui/skeleton'
</script>

<template>
  <div class="device-detail-loading" role="status">
    <p>{{ t('deviceOps.loadingDevice') }}</p>
    <SkeletonRows aria-hidden="true" :rows="5" />
  </div>
</template>

<style scoped>
.device-detail-loading { padding: 8px 0; }
.device-detail-loading p { margin: 0 0 10px; color: var(--ui-text-muted); font-size: var(--ui-font-body-sm); }
</style>
