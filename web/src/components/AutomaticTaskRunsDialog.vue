<script setup lang="ts">
import { onUnmounted, ref, watch } from 'vue'
import { CircleCheckIcon, CircleXIcon, ClockIcon, HistoryIcon, InfoIcon, RotateCwIcon, XIcon } from '@lucide/vue'
import { automationService } from '../services/automation'
import { Button } from './ui/button'
import { message } from './ui/message'
import { Pagination } from './ui/pagination'
import { Sheet, SheetContent, SheetTitle } from './ui/sheet'
import type { AutomaticTask, AutomaticTaskRun } from '../types/automation'
import {
  automaticTaskRunResult,
  automaticTaskStatus,
  formatAutomaticTaskDate
} from '../utils/automaticTaskPresentation'
import { t } from '../i18n'

const RUN_REFRESH_INTERVAL_MS = 3_000
const PAGE_SIZE = 20

const props = defineProps<{
  modelValue: boolean
  task: AutomaticTask | null
}>()

const emit = defineEmits<{ 'update:modelValue': [value: boolean] }>()
const runs = ref<AutomaticTaskRun[]>([])
const total = ref(0)
const page = ref(1)
const loading = ref(false)
const loaded = ref(false)
const runsError = ref('')
let refreshTimer: number | null = null
let requestGeneration = 0

watch([() => props.modelValue, () => props.task?.id], ([open]) => {
  clearRefresh()
  if (!open || !props.task) return
  page.value = 1
  runs.value = []
  total.value = 0
  loaded.value = false
  runsError.value = ''
  void loadRuns(false)
  refreshTimer = window.setInterval(() => void loadRuns(true), RUN_REFRESH_INTERVAL_MS)
})

onUnmounted(clearRefresh)

async function loadRuns(silent = false) {
  const taskID = props.task?.id
  if (!taskID) return
  const requestID = ++requestGeneration
  if (!silent) loading.value = true
  const result = await automationService.runs({
    taskId: taskID,
    limit: PAGE_SIZE,
    offset: (page.value - 1) * PAGE_SIZE
  })
  if (requestID !== requestGeneration || props.task?.id !== taskID) return
  loading.value = false
  loaded.value = true
  if (!result.ok) {
    runsError.value = result.error.message || t('automation.runs.loadFailed')
    if (!silent) message.error(runsError.value)
    return
  }
  runsError.value = ''
  runs.value = result.data.runs
  total.value = result.data.total
}

function clearRefresh() {
  requestGeneration++
  loading.value = false
  if (refreshTimer !== null) window.clearInterval(refreshTimer)
  refreshTimer = null
}

function handleOpenChange(open: boolean) {
  emit('update:modelValue', open)
}
</script>

<template>
  <Sheet :open="modelValue" @update:open="handleOpenChange">
    <SheetContent
      side="right"
      class="automatic-task-runs w-[min(620px,100vw)] gap-0 sm:max-w-none"
      overlay-class="automatic-task-runs-scrim"
      :show-close-button="false"
      :aria-describedby="undefined"
    >
      <header class="runs-header">
        <span class="runs-icon" aria-hidden="true"><HistoryIcon class="size-4" /></span>
        <div>
          <span>EXECUTION HISTORY</span>
          <SheetTitle>{{ task ? t('automation.runs.titleWithTask', { name: task.name }) : t('automation.runs.title') }}</SheetTitle>
        </div>
        <Button variant="ghost" size="icon" class="size-11 rounded-full" :aria-label="t('automation.runs.closeAria')" @click="handleOpenChange(false)"><XIcon aria-hidden="true" /></Button>
      </header>

      <div class="runs-body">
        <section class="runs-toolbar" :aria-label="t('automation.runs.summaryAria')">
          <div><strong>{{ loaded ? total : '—' }}</strong><span>{{ t('automation.runs.countLabel') }}</span></div>
          <Button variant="outline" class="h-10 max-sm:h-11" :loading="loading" :disabled="loading || !task" @click="loadRuns(false)">
            <RotateCwIcon v-if="!loading" aria-hidden="true" />{{ t('common.refresh') }}
          </Button>
        </section>

        <div v-if="runsError" class="runs-error" role="alert">
          <span>{{ runsError }}</span>
          <Button variant="ghost" :disabled="loading" @click="loadRuns(false)">{{ t('automation.runs.reload') }}</Button>
        </div>
        <div v-if="loading && !loaded" class="runs-state">{{ t('automation.runs.loading') }}</div>
        <div v-else-if="loaded && !runs.length" class="runs-state">
          <strong>{{ t('automation.runs.empty') }}</strong>
          <span>{{ t('automation.runs.emptyHint') }}</span>
        </div>
        <div v-else-if="runs.length" class="run-timeline" aria-live="polite">
          <article v-for="run in runs" :key="run.id" class="run-item" :class="`tone-${automaticTaskStatus(run.status).tone}`">
            <span class="run-marker" aria-hidden="true">
              <CircleCheckIcon v-if="run.status === 'success'" class="size-3.75" />
              <CircleXIcon v-else-if="run.status === 'failed'" class="size-3.75" />
              <ClockIcon v-else-if="run.status === 'running'" class="size-3.75" />
              <InfoIcon v-else class="size-3.75" />
            </span>
            <div class="run-content">
              <header>
                <time>{{ formatAutomaticTaskDate(run.scheduled_at) }}</time>
                <strong>{{ automaticTaskStatus(run.status).label }}</strong>
              </header>
              <p :class="{ 'run-error-text': run.error }">{{ automaticTaskRunResult(run) }}</p>
              <dl>
                <div><dt>{{ t('automation.runs.attempts') }}</dt><dd>{{ run.attempts }}</dd></div>
                <div><dt>{{ t('automation.runs.started') }}</dt><dd>{{ formatAutomaticTaskDate(run.started_at) }}</dd></div>
                <div><dt>{{ t('automation.runs.finished') }}</dt><dd>{{ formatAutomaticTaskDate(run.finished_at) }}</dd></div>
              </dl>
            </div>
          </article>
        </div>

        <div v-if="total > PAGE_SIZE" class="runs-pagination">
          <Pagination
            v-model:page="page"
            :items-per-page="PAGE_SIZE"
            :total="total"
            :sibling-count="0"
            show-edges
            class="mx-0 w-auto"
            @update:page="loadRuns(false)"
          />
        </div>
      </div>
    </SheetContent>
  </Sheet>
</template>

<style scoped>
:global(.automatic-task-runs-scrim) { background: color-mix(in srgb, #000 54%, transparent); }
:global(.automatic-task-runs) { border-radius: var(--ui-radius-lg) 0 0 var(--ui-radius-lg); background: var(--ui-surface); }
.runs-header { min-height: 70px; padding: 12px 18px; border-bottom: 1px solid var(--ui-border); color: var(--ui-text); width: 100%; min-width: 0; display: grid; grid-template-columns: auto minmax(0, 1fr) auto; align-items: center; gap: 10px; }
.runs-icon { width: 38px; height: 38px; border: 1px solid color-mix(in srgb, var(--ui-primary) 42%, var(--ui-border)); border-radius: var(--ui-radius-md); background: color-mix(in srgb, var(--ui-primary) 9%, transparent); color: var(--ui-primary); display: grid; place-items: center; }
.runs-header div > span { color: var(--ui-primary); font: var(--ui-font-caption)/1.2 ui-monospace, SFMono-Regular, Menlo, monospace; letter-spacing: .14em; }
.runs-header h2 { margin: 4px 0 0; color: var(--ui-text); font-size: 18px; overflow-wrap: anywhere; }
.runs-body { min-height: 0; flex: 1; padding: 0 18px 24px; overflow-y: auto; }
.runs-toolbar { min-height: 68px; border-bottom: 1px solid var(--ui-border); display: flex; align-items: center; justify-content: space-between; gap: 12px; }
.runs-toolbar strong, .runs-toolbar span { display: block; }
.runs-toolbar strong { color: var(--ui-text); font-size: 18px; }
.runs-toolbar span { margin-top: 2px; color: var(--ui-muted); font-size: var(--ui-font-caption); }
.runs-error { margin-top: 12px; padding: 10px 12px; border: 1px solid color-mix(in srgb, var(--ui-danger) 40%, var(--ui-border)); border-radius: var(--ui-radius-md); background: color-mix(in srgb, var(--ui-danger) 7%, transparent); color: var(--ui-danger); display: flex; align-items: center; justify-content: space-between; gap: 10px; font-size: var(--ui-font-body-sm); }
.runs-state { min-height: 220px; color: var(--ui-text-muted); display: grid; place-items: center; align-content: center; gap: 7px; text-align: center; }
.runs-state strong { color: var(--ui-text); }
.runs-state span { font-size: var(--ui-font-body-sm); }
.run-timeline { padding-top: 8px; }
.run-item { position: relative; min-width: 0; padding: 13px 0 13px 42px; color: var(--ui-text-muted); }
.run-item::before { content: ''; position: absolute; top: 38px; bottom: -8px; left: 15px; width: 1px; background: var(--ui-border); }
.run-item:last-child::before { display: none; }
.run-marker { position: absolute; top: 15px; left: 2px; z-index: 1; width: 28px; height: 28px; border: 1px solid currentColor; border-radius: 50%; background: var(--ui-surface-strong); display: grid; place-items: center; }
.tone-info { color: var(--ui-info); }
.tone-warning { color: var(--ui-warning); }
.tone-success { color: var(--ui-success); }
.tone-danger { color: var(--ui-danger); }
.run-content { min-width: 0; padding-bottom: 13px; border-bottom: 1px solid var(--ui-border); }
.run-content > header { display: flex; align-items: center; justify-content: space-between; gap: 12px; }
.run-content time { color: var(--ui-text-muted); font: var(--ui-font-body-sm) ui-monospace, SFMono-Regular, Menlo, monospace; }
.run-content > header strong { color: currentColor; font-size: var(--ui-font-body-sm); }
.run-content p { margin: 8px 0; color: var(--ui-text); font-size: var(--ui-font-body); line-height: 1.5; white-space: pre-wrap; overflow-wrap: anywhere; }
.run-content p.run-error-text { color: var(--ui-danger); }
.run-content dl { margin: 0; display: grid; grid-template-columns: auto 1fr auto 1fr auto 1fr; gap: 5px 8px; color: var(--ui-muted); font-size: var(--ui-font-caption); }
.run-content dl div { display: contents; }
.run-content dd { min-width: 0; margin: 0; color: var(--ui-text-muted); overflow-wrap: anywhere; }
.runs-pagination { padding-top: 16px; display: flex; justify-content: flex-end; }
@media (max-width: 640px) {
  :global(.automatic-task-runs) { border-radius: 0; }
  .runs-body { padding: 0 14px calc(88px + env(safe-area-inset-bottom)); }
  .run-content dl { grid-template-columns: auto minmax(0, 1fr); }
  .runs-pagination { justify-content: center; }
  .runs-pagination :deep(:is([data-slot="pagination-previous"], [data-slot="pagination-next"], [data-slot="pagination-link"])) { min-width: 44px; height: 44px; }
}
@media (prefers-reduced-motion: reduce) {
  :global(.automatic-task-runs), :global(.automatic-task-runs-scrim) { animation: none !important; transition-duration: 120ms !important; }
}
</style>
