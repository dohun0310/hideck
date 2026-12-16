<script setup lang="ts">
import { t } from '../../i18n'
import type { UpstreamProxy } from '../../types/api'

defineProps<{ editing: boolean }>()
defineEmits<{ save: [] }>()

const open = defineModel<boolean>({ required: true })
const form = defineModel<UpstreamProxy>('form', { required: true })
</script>

<template>
  <el-drawer
    v-model="open"
    :title="editing ? t('proxyTraffic.upstreamEditor.editTitle') : t('proxyTraffic.upstreamEditor.addTitle')"
    size="min(92vw, 520px)"
  >
    <div class="proxy-editor">
      <section>
        <header><span></span><h3>{{ t('proxyTraffic.upstreamEditor.proxyInfo') }}</h3></header>
        <div class="proxy-editor-grid">
          <label>
            <span>{{ t('proxyTraffic.upstreamEditor.proxyId') }}</span>
            <el-input v-model="form.id" :disabled="editing" :placeholder="t('proxyTraffic.upstreamEditor.idPlaceholder')" />
          </label>
          <label>
            <span>{{ t('proxyTraffic.upstreamEditor.name') }}</span>
            <el-input v-model="form.name" :placeholder="t('proxyTraffic.upstreamEditor.namePlaceholder')" />
          </label>
        </div>
        <label>
          <span>{{ t('proxyTraffic.upstreamEditor.socks5Address') }}</span>
          <el-input v-model="form.addr" :placeholder="t('proxyTraffic.upstreamEditor.addressPlaceholder')" />
          <small>{{ t('proxyTraffic.upstreamEditor.addressHint') }} {{ t('proxyTraffic.address.ipv6Hint') }}</small>
        </label>
        <div class="proxy-editor-toggle">
          <div>
            <strong>{{ t('proxyTraffic.upstreamEditor.enableProxy') }}</strong>
            <small>{{ t('proxyTraffic.upstreamEditor.enableProxyHint') }}</small>
          </div>
          <el-switch v-model="form.enabled" :aria-label="t('proxyTraffic.upstreamEditor.enableProxy')" />
        </div>
      </section>

      <section>
        <header class="is-auth"><span></span><h3>{{ t('proxyTraffic.upstreamEditor.authOptional') }}</h3></header>
        <div class="proxy-editor-grid">
          <label>
            <span>{{ t('proxyTraffic.upstreamEditor.username') }}</span>
            <el-input v-model="form.username" :placeholder="t('proxyTraffic.upstreamEditor.leaveEmptyNoAuth')" />
          </label>
          <label>
            <span>{{ t('proxyTraffic.upstreamEditor.password') }}</span>
            <el-input
              v-model="form.password"
              type="password"
              show-password
              :placeholder="t('proxyTraffic.upstreamEditor.leaveEmptyNoAuth')"
            />
            <small>{{ t('proxyTraffic.upstreamEditor.passwordKeepHint') }}</small>
          </label>
        </div>
      </section>
    </div>

    <template #footer>
      <div class="proxy-editor-footer">
        <el-button @click="open = false">{{ t('common.cancel') }}</el-button>
        <el-button type="primary" @click="$emit('save')">
          {{ editing ? t('proxyTraffic.upstreamEditor.update') : t('proxyTraffic.upstreamEditor.create') }}
        </el-button>
      </div>
    </template>
  </el-drawer>
</template>

<style scoped>
.proxy-editor { display: grid; gap: 24px; padding-bottom: 24px; }
.proxy-editor section { display: grid; gap: 16px; }
.proxy-editor header { min-height: 29px; display: flex; align-items: center; gap: 8px; border-bottom: 1px solid var(--ui-border); }
.proxy-editor header > span { width: 3px; height: 16px; border-radius: 2px; background: var(--ui-primary); }
.proxy-editor header.is-auth > span { background: var(--ui-warning); }
.proxy-editor h3 { margin: 0; color: var(--ui-text); font-size: 13px; font-weight: 700; }
.proxy-editor-grid { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); align-items: start; gap: 16px; }
.proxy-editor label { min-width: 0; display: grid; gap: 6px; }
.proxy-editor label > span { color: var(--ui-text-muted); font: 700 var(--ui-font-caption) ui-monospace, SFMono-Regular, Menlo, monospace; letter-spacing: .06em; text-transform: uppercase; }
.proxy-editor label > small { color: var(--ui-text-muted); font-size: var(--ui-font-body-sm); line-height: 1.5; }
.proxy-editor-toggle { min-height: 66px; padding: 12px; display: flex; align-items: center; justify-content: space-between; gap: 16px; border: 1px solid var(--ui-border); border-radius: var(--ui-radius-lg); background: var(--ui-surface-muted); }
.proxy-editor-toggle div { min-width: 0; display: grid; gap: 3px; }
.proxy-editor-toggle strong { color: var(--ui-text); font-size: 13px; }
.proxy-editor-toggle small { color: var(--ui-text-muted); font-size: var(--ui-font-body-sm); }
.proxy-editor-footer { display: flex; justify-content: flex-end; gap: 8px; }

@media (max-width: 560px) {
  .proxy-editor-grid { grid-template-columns: minmax(0, 1fr); }
  .proxy-editor-footer .el-button { min-height: 44px; flex: 1; }
}
</style>
