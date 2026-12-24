<script setup lang="ts">
import { computed } from 'vue'
import { HistoryIcon, PencilIcon, PlayIcon, Trash2Icon } from '@lucide/vue'
import type { AutomaticTask } from '../../types/automation'
import {
  automaticTaskEnvironmentLabel,
  automaticTaskNextRun,
  automaticTaskPayloadSummary,
  automaticTaskScheduleLabel,
  automaticTaskStatus,
  automaticTaskSummary,
  automaticTaskTypeLabel,
  formatAutomaticTaskDate
} from '../../utils/automaticTaskPresentation'
import { t } from '../../i18n'
import { Button } from '../ui/button'
import { Switch } from '../ui/switch'
import { Tooltip, TooltipContent, TooltipTrigger } from '../ui/tooltip'

const props = defineProps<{
  tasks: AutomaticTask[]
  selectedTaskId: number | null
  loading: boolean
  loaded: boolean
  error: string
  runningTaskId: number | null
  togglingTaskId: number | null
  deletingTaskId: number | null
}>()

const emit = defineEmits<{
  select: [task: AutomaticTask]
  toggle: [task: AutomaticTask, enabled: boolean]
  run: [task: AutomaticTask]
  history: [task: AutomaticTask]
  edit: [task: AutomaticTask]
  delete: [task: AutomaticTask]
  refresh: []
}>()

const summary = computed(() => automaticTaskSummary(props.tasks))
const summaryNextRun = computed(() => summary.value.nextRunAt
  ? formatAutomaticTaskDate(summary.value.nextRunAt)
  : t('automation.list.none'))

function actionBusy(taskId: number): boolean {
  return [props.runningTaskId, props.togglingTaskId, props.deletingTaskId].includes(taskId)
}

function selectFromKeyboard(event: KeyboardEvent, task: AutomaticTask) {
  if (!['Enter', ' '].includes(event.key)) return
  event.preventDefault()
  emit('select', task)
}
</script>

<template>
  <section class="task-list-region" :aria-label="t('automation.list.regionAria')" :aria-busy="loading">
    <header class="task-summary" :aria-label="t('automation.list.summaryAria')">
      <span><b>{{ summary.total }}</b> {{ t('automation.list.totalSuffix') }}</span>
      <span><b>{{ summary.enabled }}</b> {{ t('automation.list.enabledSuffix') }}</span>
      <span><b>{{ summary.running }}</b> {{ t('automation.list.runningSuffix') }}</span>
      <span>{{ t('automation.list.nextRun') }} <strong>{{ summaryNextRun }}</strong></span>
    </header>

    <div v-if="error" class="task-state task-error" role="alert">
      <span>{{ error }}</span>
      <Button variant="ghost" :disabled="loading" @click="emit('refresh')">{{ t('automation.list.reload') }}</Button>
    </div>
    <div v-if="loading && !loaded" class="task-state">{{ t('automation.list.loading') }}</div>
    <div v-else-if="loaded && !tasks.length" class="task-state task-empty">
      <strong>{{ t('automation.list.empty') }}</strong>
      <span>{{ t('automation.list.emptyHint') }}</span>
    </div>
    <div v-else-if="tasks.length" class="task-table" role="table" :aria-label="t('automation.list.tableAria')">
      <div class="task-row task-table-head" role="row">
        <span role="columnheader">{{ t('automation.list.colTask') }}</span>
        <span role="columnheader">{{ t('automation.list.colDevice') }}</span>
        <span role="columnheader">{{ t('automation.list.colType') }}</span>
        <span role="columnheader">{{ t('automation.list.colSchedule') }}</span>
        <span role="columnheader">{{ t('automation.list.colNextRun') }}</span>
        <span role="columnheader">{{ t('automation.list.colStatus') }}</span>
        <span role="columnheader">{{ t('automation.list.colEnabled') }}</span>
        <span role="columnheader">{{ t('automation.list.colActions') }}</span>
      </div>

      <article
        v-for="task in tasks"
        :key="task.id"
        class="task-row task-item"
        :class="{ selected: selectedTaskId === task.id }"
        role="row"
        tabindex="0"
        :aria-selected="selectedTaskId === task.id"
        @click="emit('select', task)"
        @keydown.self="selectFromKeyboard($event, task)"
      >
        <span class="task-cell task-identity" role="cell" :data-label="t('automation.list.colTask')">
          <b>{{ task.name }}</b>
          <small>{{ automaticTaskPayloadSummary(task) }}</small>
        </span>
        <span class="task-cell" role="cell" :data-label="t('automation.list.colDevice')">
          <b>{{ task.device_id || t('automation.list.noDevice') }}</b>
          <small class="task-code">{{ task.profile_iccid || t('automation.list.noSim') }}</small>
        </span>
        <span class="task-cell" role="cell" :data-label="t('automation.list.colType')">
          <b>{{ automaticTaskTypeLabel(task) }}</b>
          <small>{{ automaticTaskEnvironmentLabel(task) }}</small>
        </span>
        <span class="task-cell" role="cell" :data-label="t('automation.list.colSchedule')">
          <b class="task-code">{{ automaticTaskScheduleLabel(task) }}</b>
          <small>{{ task.timezone || t('automation.list.noTimezone') }}</small>
        </span>
        <span class="task-cell task-next-run" role="cell" :data-label="t('automation.list.colNextRun')">
          <b>{{ automaticTaskNextRun(task) }}</b>
        </span>
        <span class="task-cell" role="cell" :data-label="t('automation.list.colStatus')">
          <span class="task-status" :class="`tone-${automaticTaskStatus(task.last_status).tone}`">
            {{ automaticTaskStatus(task.last_status).label }}
          </span>
        </span>
        <span class="task-cell task-toggle" role="cell" :data-label="t('automation.list.colEnabled')">
          <Switch
            class="task-switch"
            :model-value="task.enabled"
            :loading="togglingTaskId === task.id"
            :disabled="actionBusy(task.id)"
            :aria-label="task.enabled ? t('automation.list.disableAria', { name: task.name }) : t('automation.list.enableAria', { name: task.name })"
            @click.stop
            @update:model-value="emit('toggle', task, Boolean($event))"
          />
        </span>
        <span class="task-cell task-actions" role="cell" :data-label="t('automation.list.colActions')" @click.stop>
          <Tooltip>
            <TooltipTrigger as-child>
              <Button
                variant="ghost"
                size="icon"
                :loading="runningTaskId === task.id"
                :disabled="actionBusy(task.id)"
                :aria-label="t('automation.list.runNowAria', { name: task.name })"
                @click="emit('run', task)"
              ><PlayIcon v-if="runningTaskId !== task.id" aria-hidden="true" /></Button>
            </TooltipTrigger>
            <TooltipContent>{{ t('automation.list.runNow') }}</TooltipContent>
          </Tooltip>
          <Tooltip>
            <TooltipTrigger as-child>
              <Button variant="ghost" size="icon" :disabled="actionBusy(task.id)" :aria-label="t('automation.list.historyAria', { name: task.name })" @click="emit('history', task)"><HistoryIcon aria-hidden="true" /></Button>
            </TooltipTrigger>
            <TooltipContent>{{ t('automation.list.history') }}</TooltipContent>
          </Tooltip>
          <Tooltip>
            <TooltipTrigger as-child>
              <Button variant="ghost" size="icon" :disabled="actionBusy(task.id)" :aria-label="t('automation.list.editAria', { name: task.name })" @click="emit('edit', task)"><PencilIcon aria-hidden="true" /></Button>
            </TooltipTrigger>
            <TooltipContent>{{ t('common.edit') }}</TooltipContent>
          </Tooltip>
          <Tooltip>
            <TooltipTrigger as-child>
              <Button variant="ghost" size="icon" class="text-destructive hover:text-destructive" :loading="deletingTaskId === task.id" :disabled="actionBusy(task.id)" :aria-label="t('automation.list.deleteAria', { name: task.name })" @click="emit('delete', task)"><Trash2Icon v-if="deletingTaskId !== task.id" aria-hidden="true" /></Button>
            </TooltipTrigger>
            <TooltipContent>{{ t('common.delete') }}</TooltipContent>
          </Tooltip>
        </span>
      </article>
    </div>
  </section>
</template>

<style scoped>
.task-list-region { min-width: 0; container-type: inline-size; }
.task-summary { padding: 10px 8px; display: flex; align-items: center; flex-wrap: wrap; gap: 6px 16px; color: var(--ui-muted); font-size: var(--ui-font-body-sm); }
.task-summary b, .task-summary strong { color: var(--ui-text); font-weight: 600; }
.task-state { padding: 20px 8px; border-top: 1px solid var(--ui-border); color: var(--ui-muted); display: grid; gap: 4px; font-size: var(--ui-font-body-sm); }
.task-state strong { color: var(--ui-text); }
.task-error { grid-template-columns: minmax(0, 1fr) auto; align-items: center; color: var(--ui-danger); overflow-wrap: anywhere; }
.task-table { min-width: 0; }
.task-row { display: grid; grid-template-columns: minmax(100px, 1.15fr) minmax(82px, .9fr) minmax(76px, .8fr) minmax(88px, .9fr) minmax(90px, .95fr) minmax(58px, .65fr) 50px 152px; }
.task-table-head { align-items: stretch; color: var(--ui-muted); font-size: var(--ui-font-caption); }
.task-table-head > span { padding: 8px 6px; border-block: 1px solid var(--ui-border); }
.task-item { min-height: 58px; border-bottom: 1px solid var(--ui-border-muted); color: var(--ui-text); cursor: pointer; }
.task-item.selected { background: var(--ui-selected); box-shadow: inset 2px 0 var(--ui-primary); }
.task-item:focus-visible { outline: 2px solid var(--ui-primary); outline-offset: -2px; }
.task-cell { min-width: 0; padding: 6px; display: flex; flex-direction: column; justify-content: center; }
.task-cell b, .task-cell small { min-width: 0; display: block; overflow-wrap: anywhere; }
.task-cell b { color: var(--ui-text); font-size: var(--ui-font-body-sm); font-weight: 600; }
.task-identity b { font-size: var(--ui-font-body); }
.task-cell small { color: var(--ui-muted); font-size: var(--ui-font-caption); }
.task-code { font-family: ui-monospace, SFMono-Regular, Menlo, monospace; }
.task-status { font-size: var(--ui-font-body-sm); overflow-wrap: anywhere; }
.tone-neutral { color: var(--ui-muted); }
.tone-info { color: var(--ui-info); }
.tone-warning { color: var(--ui-warning); }
.tone-success { color: var(--ui-success); }
.tone-danger { color: var(--ui-danger); }
.task-toggle { align-items: center; }
.task-actions { flex-direction: row; justify-content: flex-end; align-items: center; gap: 0; }
.task-actions [data-slot="button"] { width: 34px; height: 36px; }
/* Widens the switch hit area to 44px without changing its drawn size. */
.task-switch { position: relative; }
.task-switch::after { content: ''; position: absolute; inset: -13px -6px; }
@media (hover: hover) and (pointer: fine) {
  .task-item:hover:not(.selected) { background: var(--ui-surface-muted); }
}
@container (max-width: 790px) {
  .task-table-head { display: none; }
  .task-item { grid-template-columns: minmax(0, 1fr) minmax(0, 1fr) minmax(0, 1fr) auto; padding-block: 4px; }
  .task-cell::before { content: attr(data-label); color: var(--ui-muted); font-size: var(--ui-font-caption); }
  .task-identity { grid-column: 1; }
  .task-identity::before, .task-toggle::before, .task-actions::before { display: none; }
  .task-toggle { grid-column: 4; grid-row: 1; }
  .task-actions { grid-column: 4; grid-row: 2; }
}
@container (max-width: 520px) {
  .task-item { grid-template-columns: minmax(0, 1fr) minmax(0, 1fr); }
  .task-toggle { grid-column: 2; justify-self: end; }
  .task-actions { grid-column: 1 / -1; grid-row: auto; }
  .task-actions [data-slot="button"] { width: 44px; height: 44px; }
}
</style>
