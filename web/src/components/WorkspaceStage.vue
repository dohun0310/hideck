<script setup lang="ts">
withDefaults(defineProps<{
  /** Retained for callers using the former decorative eyebrow. */
  kicker: string
  title: string
  subtitle?: string
  status?: string
  tone?: 'success' | 'warning' | 'danger' | 'neutral'
  compact?: boolean
}>(), {
  subtitle: '',
  status: '',
  tone: 'neutral',
  compact: false
})
</script>

<template>
  <section class="workspace-stage" :class="{ 'is-compact': compact, 'has-aside': $slots.aside }">
    <div class="workspace-stage-main">
      <header class="ui-heading-row">
        <div>
          <h1 class="ui-page-title">{{ title }}</h1>
          <p v-if="subtitle" class="ui-page-description">{{ subtitle }}</p>
        </div>
        <div v-if="$slots.actions" class="ui-heading-actions">
          <slot name="actions" />
        </div>
      </header>
      <div v-if="status || $slots.default" class="workspace-stage-content">
        <span v-if="status" class="workspace-stage-status" :class="`is-${tone}`">{{ status }}</span>
        <slot />
      </div>
    </div>
    <aside v-if="$slots.aside" class="workspace-stage-aside">
      <slot name="aside" />
    </aside>
  </section>
</template>

<style scoped>
.workspace-stage {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  margin-bottom: var(--ui-section-gap);
  border-bottom: 1px solid var(--ui-border);
}

.workspace-stage.has-aside { grid-template-columns: minmax(0, 1fr) minmax(260px, 34%); }
.workspace-stage.has-aside.is-compact { grid-template-columns: minmax(0, 1fr) minmax(340px, 36%); }
.workspace-stage-main, .workspace-stage-aside { min-width: 0; padding: var(--ui-section-gap); }
.workspace-stage.is-compact .workspace-stage-main, .workspace-stage.is-compact .workspace-stage-aside { padding-block: 16px; }
.workspace-stage-aside { border-inline-start: 1px solid var(--ui-border); }

.workspace-stage-content {
  display: flex;
  flex-wrap: wrap;
  align-items: baseline;
  gap: 8px 16px;
  margin-top: 12px;
}

.workspace-stage-status {
  display: inline-flex;
  align-items: baseline;
  gap: 6px;
  color: var(--ui-text-muted);
  font-size: var(--ui-font-caption);
  font-weight: 650;
}

.workspace-stage-status::before {
  width: 6px;
  height: 6px;
  flex: 0 0 6px;
  border-radius: 50%;
  background: currentColor;
  content: '';
}

.workspace-stage-status.is-success { color: var(--ui-success); }
.workspace-stage-status.is-warning { color: var(--ui-warning); }
.workspace-stage-status.is-danger { color: var(--ui-danger); }

:deep(.workspace-stage-pills) { display: flex; flex-wrap: wrap; gap: 4px 14px; }
:deep(.workspace-stage-pill) { color: var(--ui-text-muted); font-size: var(--ui-font-caption); }
:deep(.workspace-stage-pill strong) { color: var(--ui-text); font-variant-numeric: tabular-nums; }

:deep(.workspace-stage-stats) {
  display: grid;
  gap: 8px;
  margin: 0;
}

.is-compact :deep(.workspace-stage-stats) { grid-template-columns: repeat(3, minmax(0, 1fr)); }
:deep(.workspace-stage-stats dt) { color: var(--ui-text-muted); font-size: var(--ui-font-caption); }
:deep(.workspace-stage-stats dd) { margin: 2px 0 0; font-weight: 650; font-variant-numeric: tabular-nums; overflow-wrap: anywhere; }

@media (max-width: 980px) {
  .workspace-stage.has-aside, .workspace-stage.has-aside.is-compact { grid-template-columns: minmax(0, 1fr); }
  .workspace-stage-aside { border-inline-start: 0; border-top: 1px solid var(--ui-border); }
}

@media (max-width: 500px) {
  .is-compact :deep(.workspace-stage-stats) { grid-template-columns: repeat(auto-fit, minmax(min(100%, 100px), 1fr)); }
}
</style>
