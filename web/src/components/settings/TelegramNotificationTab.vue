<script setup lang="ts">
import { computed } from 'vue'
import { t } from '../../i18n'
import { storeToRefs } from 'pinia'
import { useSettingsStore } from '../../stores/settings'
import RefreshButton from '../RefreshButton.vue'

const settingsStore = useSettingsStore()
const { telegramForm, refreshingTelegramBinding } = storeToRefs(settingsStore)
const boundTarget = computed(() => Number(telegramForm.value.bound_chat_id) || 0)
const recordingModeOptions = computed(() => [
  { label: t('notificationUi.telegramVoice'), value: 'voice' },
  { label: t('notificationUi.telegramAudio'), value: 'audio' }
])
</script>

<template>
  <section class="min-w-0" aria-labelledby="telegram-settings-title">
    <div class="mb-5 flex items-center justify-between gap-4">
      <div class="min-w-0">
        <h4 id="telegram-settings-title" class="text-base font-semibold text-[var(--ui-text)]">Telegram Bot</h4>
        <el-link href="https://t.me/BotFather" target="_blank" rel="noopener noreferrer" type="primary">
          @BotFather
        </el-link>
      </div>
      <el-switch v-model="telegramForm.enabled" :aria-label="t('notificationUi.telegramEnable')" />
    </div>

    <div class="mb-5 flex min-h-11 flex-wrap items-center justify-between gap-3 border-y border-[var(--ui-border)] py-3" aria-live="polite">
      <div class="flex min-w-0 items-center gap-2 text-sm">
        <span
          class="h-2.5 w-2.5 shrink-0 rounded-full"
          :class="boundTarget ? 'bg-[var(--ui-success)]' : 'bg-[var(--ui-warning)]'"
          aria-hidden="true"
        />
        <span class="break-all text-[var(--ui-text)]">
          {{ boundTarget ? t('notificationUi.boundRecipients', { users: boundTarget }) : t('notificationUi.telegramActivate') }}
        </span>
      </div>
      <RefreshButton :loading="refreshingTelegramBinding" @click="settingsStore.refreshTelegramBinding()" />
    </div>

    <p v-if="telegramForm.binding_error" class="mb-4 text-sm text-red-600 dark:text-red-300" role="alert">
      {{ t('notificationUi.telegramBindingError') }}{{ telegramForm.binding_error }}
    </p>

    <div class="space-y-4">
      <div class="space-y-1">
        <label for="telegram-bot-token" class="text-xs font-semibold text-[var(--ui-muted)]">Bot Token</label>
        <el-input
          id="telegram-bot-token"
          v-model="telegramForm.bot_token"
          :disabled="!telegramForm.enabled"
          type="password"
          show-password
          autocomplete="off"
          placeholder="123456789:ABC..."
        />
      </div>

      <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
        <div class="space-y-1">
          <label for="telegram-admin-id" class="text-xs font-semibold text-[var(--ui-muted)]">{{ t('notificationUi.telegramAdminId') }}</label>
          <el-input id="telegram-admin-id" v-model="telegramForm.admin_id" :disabled="!telegramForm.enabled" type="number" inputmode="numeric" :placeholder="t('notificationUi.telegramExample')" />
        </div>
        <div class="space-y-1">
          <label for="telegram-chat-id" class="text-xs font-semibold text-[var(--ui-muted)]">{{ t('notificationUi.telegramChatId') }}</label>
          <el-input id="telegram-chat-id" v-model="telegramForm.chat_id" :disabled="!telegramForm.enabled" type="number" inputmode="numeric" :placeholder="t('notificationUi.telegramAutomatic')" />
        </div>
      </div>

      <div class="space-y-1">
        <span id="telegram-recording-mode-label" class="text-xs font-semibold text-[var(--ui-muted)]">{{ t('notificationUi.telegramRecording') }}</span>
        <el-segmented
          v-model="telegramForm.recording_mode"
          :options="recordingModeOptions"
          :disabled="!telegramForm.enabled"
          aria-labelledby="telegram-recording-mode-label"
          block
        />
      </div>

      <div class="grid grid-cols-1 gap-4 lg:grid-cols-2">
        <div class="space-y-1">
          <label for="telegram-base-url" class="text-xs font-semibold text-[var(--ui-muted)]">{{ t('notificationUi.telegramReverseProxy') }}</label>
          <el-input id="telegram-base-url" v-model="telegramForm.base_url" :disabled="!telegramForm.enabled" placeholder="https://example.com/bot%s/%s" />
        </div>
        <div class="space-y-1">
          <label for="telegram-proxy" class="text-xs font-semibold text-[var(--ui-muted)]">{{ t('notificationUi.telegramHttpProxy') }}</label>
          <el-input id="telegram-proxy" v-model="telegramForm.proxy" :disabled="!telegramForm.enabled" placeholder="http://127.0.0.1:7890" />
        </div>
      </div>
    </div>
  </section>
</template>
