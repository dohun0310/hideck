<script setup lang="ts">
import { Input } from '../ui/input'
import { PasswordInput } from '../ui/input-group'
import { Switch } from '../ui/switch'
import { t } from '../../i18n'
import { storeToRefs } from 'pinia'
import { useNotificationQR } from '../../composables/useNotificationQR'
import { useSettingsStore } from '../../stores/settings'
import NotificationQrConnect from './NotificationQrConnect.vue'

const settingsStore = useSettingsStore()
const { qqForm } = storeToRefs(settingsStore)
const qr = useNotificationQR('qq', {
  onApplied: async () => { await settingsStore.refreshNotificationChannel('qq') }
})
</script>

<template>
  <div class="grid min-w-0 grid-cols-1 gap-6 xl:grid-cols-[minmax(260px,340px)_minmax(0,1fr)]">
    <NotificationQrConnect
      :title="t('notificationUi.qqScan')"
      :connected="qqForm.enabled"
      :session="qr.session.value"
      :busy="qr.loading.value"
      :polling="qr.polling.value"
      :error="qr.error.value"
      @start="qr.start()"
      @cancel="qr.cancel()"
    />

    <section class="min-w-0" aria-labelledby="qq-manual-title">
      <div class="mb-5 flex items-center justify-between gap-4">
        <h4 id="qq-manual-title" class="text-base font-semibold text-[var(--ui-text)]">{{ t('notificationUi.qqTitle') }}</h4>
        <Switch v-model="qqForm.enabled" :aria-label="t('notificationUi.qqEnable')" />
      </div>
      <div class="space-y-4">
        <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
          <div class="space-y-1">
            <label for="qq-app-id" class="text-xs font-semibold text-[var(--ui-muted)]">App ID</label>
            <Input id="qq-app-id" v-model="qqForm.app_id" placeholder="QQ Bot App ID" />
          </div>
          <div class="space-y-1">
            <label for="qq-app-secret" class="text-xs font-semibold text-[var(--ui-muted)]">App Secret</label>
            <PasswordInput id="qq-app-secret" v-model="qqForm.app_secret" placeholder="********" />
          </div>
        </div>
        <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
          <div class="space-y-1">
            <label for="qq-group-ids" class="text-xs font-semibold text-[var(--ui-muted)]">{{ t('notificationUi.qqGroupId') }}</label>
            <Input id="qq-group-ids" v-model="qqForm.group_ids" :placeholder="t('notificationUi.commaSeparated')" />
          </div>
          <div class="space-y-1">
            <label for="qq-direct-ids" class="text-xs font-semibold text-[var(--ui-muted)]">{{ t('notificationUi.qqDirectId') }}</label>
            <Input id="qq-direct-ids" v-model="qqForm.direct_ids" :placeholder="t('notificationUi.qqAutoLink')" />
          </div>
        </div>
      </div>
    </section>
  </div>
</template>
