<script setup lang="ts">
import {
  Clock24Regular,
  Dismiss24Regular,
  Edit24Regular,
} from '@vicons/fluent'
import type { AutomaticTask } from '../../types/automation'
import {
  automaticTaskEnvironmentLabel,
  automaticTaskPayloadSummary,
  automaticTaskTypeLabel
} from '../../utils/automaticTaskPresentation'
import { t } from '../../i18n'

defineProps<{ task: AutomaticTask }>()

const emit = defineEmits<{
  close: []
  edit: [task: AutomaticTask]
  history: [task: AutomaticTask]
}>()
</script>

<template>
  <aside class="task-detail" :aria-label="t('automation.detail.aria')">
    <header>
      <div>
        <h2>{{ task.name }}</h2>
      </div>
      <el-button text :aria-label="t('automation.detail.closeAria')" @click="emit('close')"><el-icon><Dismiss24Regular /></el-icon></el-button>
    </header>

    <section class="detail-panel">
      <h3>{{ t('automation.detail.profileTitle') }}</h3>
      <dl>
        <div><dt>{{ t('automation.detail.taskType') }}</dt><dd>{{ automaticTaskTypeLabel(task) }}</dd></div>
        <div><dt>{{ t('automation.detail.environment') }}</dt><dd>{{ automaticTaskEnvironmentLabel(task) }}</dd></div>
        <div><dt>{{ t('automation.detail.content') }}</dt><dd>{{ automaticTaskPayloadSummary(task) }}</dd></div>
        <div><dt>{{ t('automation.detail.holdDuration') }}</dt><dd>{{ task.task_type === 'call' ? (task.payload.hold_seconds ? t('automation.detail.holdSeconds', { seconds: task.payload.hold_seconds }) : t('automation.detail.missing')) : t('automation.detail.notApplicable') }}</dd></div>
        <div><dt>{{ t('automation.detail.retry') }}</dt><dd>{{ t('automation.detail.retryCount', { count: task.retry_count }) }}</dd></div>
        <div><dt>{{ t('automation.detail.notify') }}</dt><dd :class="task.notify ? 'enabled' : ''">{{ task.notify ? t('automation.detail.notifyOn') : t('automation.detail.notifyOff') }}</dd></div>
      </dl>
    </section>

    <section class="detail-panel identity-panel">
      <h3>{{ t('automation.detail.targetTitle') }}</h3>
      <dl>
        <div><dt>{{ t('automation.detail.device') }}</dt><dd>{{ task.device_id || t('automation.detail.unbound') }}</dd></div>
        <div><dt>ICCID</dt><dd class="detail-code">{{ task.profile_iccid || t('automation.detail.unbound') }}</dd></div>
      </dl>
    </section>

    <footer>
      <el-button @click="emit('history', task)"><el-icon><Clock24Regular /></el-icon>{{ t('automation.detail.history') }}</el-button>
      <el-button type="primary" plain @click="emit('edit', task)"><el-icon><Edit24Regular /></el-icon>{{ t('automation.detail.edit') }}</el-button>
    </footer>
  </aside>
</template>

<style scoped>
.task-detail { min-width: 0; padding: 12px; border-inline-start: 1px solid var(--ui-border); background: var(--ui-surface); }
.task-detail > header { display: flex; align-items: center; justify-content: space-between; gap: 8px; }
.task-detail h2 { margin: 0; color: var(--ui-text); font-size: var(--ui-font-title); font-weight: var(--ui-font-weight-title); overflow-wrap: anywhere; }
.task-detail > header :deep(.el-button) { width: 44px; height: 44px; flex: 0 0 44px; }
.detail-panel { padding-block: 10px; border-top: 1px solid var(--ui-border); }
.detail-panel h3 { margin: 0 0 4px; color: var(--ui-text); font-size: var(--ui-font-body); font-weight: 600; }
.detail-panel dl { margin: 0; }
.detail-panel dl > div { min-height: 32px; display: grid; grid-template-columns: minmax(0, 1fr) minmax(0, 1fr); align-items: center; gap: 8px; padding-block: 4px; }
.detail-panel dt, .detail-panel dd { font-size: var(--ui-font-body-sm); overflow-wrap: anywhere; }
.detail-panel dt { color: var(--ui-muted); }
.detail-panel dd { margin: 0; color: var(--ui-text); text-align: end; }
.detail-panel dd.enabled { color: var(--ui-success); }
.detail-code { font-family: ui-monospace, SFMono-Regular, Menlo, monospace; }
.task-detail > footer { display: flex; flex-wrap: wrap; gap: 8px; }
.task-detail > footer :deep(.el-button) { min-height: 44px; margin: 0; }
@container (max-width: 930px) {
  .task-detail { border-top: 1px solid var(--ui-border); border-inline-start: 0; display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 4px 12px; }
  .task-detail > header, .task-detail > footer { grid-column: 1 / -1; }
}
@container (max-width: 510px) {
  .task-detail { grid-template-columns: minmax(0, 1fr); }
}
</style>
