<script setup lang="ts">
import { Add24Regular, ArrowClockwise24Regular } from '@vicons/fluent'
import { t } from '../../i18n'
import EmptyState from '../EmptyState.vue'
import ListSkeleton from '../ListSkeleton.vue'

defineProps<{
  addLabel: string
  empty: boolean
  emptySubtitle: string
  emptyTitle: string
  loading: boolean
  refreshing: boolean
  subtitle: string
  title: string
  titleId: string
}>()

defineEmits<{
  add: []
  refresh: []
}>()
</script>

<template>
  <section class="proxy-inventory" :aria-labelledby="titleId">
    <header class="proxy-inventory-header">
      <div class="proxy-inventory-heading">
        <h2 :id="titleId">{{ title }}</h2>
        <p>{{ subtitle }}</p>
      </div>

      <div class="proxy-inventory-actions">
        <el-button :loading="refreshing" @click="$emit('refresh')">
          <el-icon aria-hidden="true"><ArrowClockwise24Regular /></el-icon>
          {{ refreshing ? t('proxyTraffic.shell.refreshing') : t('common.refresh') }}
        </el-button>
        <el-button type="primary" @click="$emit('add')">
          <el-icon aria-hidden="true"><Add24Regular /></el-icon>
          {{ addLabel }}
        </el-button>
      </div>
    </header>

    <slot name="tools" />
    <ListSkeleton v-if="loading && empty" :rows="3" />
    <EmptyState
      v-else-if="empty"
      compact
      :title="emptyTitle"
      :subtitle="emptySubtitle"
    />
    <slot v-else />
  </section>
</template>

<style scoped>
.proxy-inventory { min-width: 0; }
.proxy-inventory-header { padding-block: 12px; display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: 8px 16px; border-bottom: 1px solid var(--ui-border); }
.proxy-inventory-heading { min-width: 0; }
.proxy-inventory-heading h2 { margin: 0; color: var(--ui-text); font-size: var(--ui-font-title); font-weight: var(--ui-font-weight-title); }
.proxy-inventory-heading p { margin: 3px 0 0; color: var(--ui-muted); font-size: var(--ui-font-body-sm); }
.proxy-inventory-actions { display: flex; flex-wrap: wrap; gap: 8px; }
.proxy-inventory-actions :deep(.el-button) { min-height: 36px; margin: 0; }
@media (max-width: 640px) { .proxy-inventory-actions :deep(.el-button) { min-height: 44px; } }
</style>
