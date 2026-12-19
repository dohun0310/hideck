<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { storeToRefs } from 'pinia'
import { Button } from '../components/ui/button'
import { ComboboxSelect } from '../components/ui/combobox'
import { Input } from '../components/ui/input'
import { PasswordInput } from '../components/ui/input-group'
import { message } from '../components/ui/message'
import { MessageBox } from '../components/ui/message-box'
import { NumberField } from '../components/ui/number-field'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '../components/ui/select'
import { Switch } from '../components/ui/switch'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '../components/ui/tabs'
import { Textarea } from '../components/ui/textarea'
import { ToggleGroup, ToggleGroupItem } from '../components/ui/toggle-group'
import { useSettingsStore } from '../stores/settings'
import { useAuthStore } from '../stores/auth'
import { useDevicesStore } from '../stores/devices'
import type { PasswordCredentialStatus } from '../types/credentials'
import FieldRow from '../components/FieldRow.vue'
import QQNotificationTab from '../components/settings/QQNotificationTab.vue'
import TelegramNotificationTab from '../components/settings/TelegramNotificationTab.vue'
import WeComBotNotificationTab from '../components/settings/WeComBotNotificationTab.vue'
import WeixinNotificationTab from '../components/settings/WeixinNotificationTab.vue'
import FeishuNotificationTab from '../components/settings/FeishuNotificationTab.vue'
import AutoAnswerSettings from '../components/settings/AutoAnswerSettings.vue'
import McpSettings from '../components/settings/McpSettings.vue'
import RestApiSettings from '../components/settings/RestApiSettings.vue'
import WebDAVArchiveSettings from '../components/settings/WebDAVArchiveSettings.vue'
import TelegramCallSettings from '../components/settings/TelegramCallSettings.vue'
import TwoFactorSettings from '../components/settings/TwoFactorSettings.vue'
import { PlusIcon, SaveIcon, Trash2Icon } from '@lucide/vue'
import { formatDeviceDateTime } from '../utils/deviceTime'
import { useTheme } from '../composables/useTheme'
import { THEME_PREFERENCES, type ThemePreference } from '../utils/theme'
import { t, useLocale } from '../i18n'
import type { AppLocale } from '../utils/locale'

const settingsStore = useSettingsStore()
const devicesStore = useDevicesStore()
const authStore = useAuthStore()
const { preference: themePreference, setPreference: setThemePreference } = useTheme()
const themeOptions = computed(() => THEME_PREFERENCES.map((value) => ({ label: t(`theme.${value}`), value })))
const { locale, setLocale } = useLocale()
const { systemInfo, loadingNotifications, savingNotifications, testingWebhook, testingBark, testingEmail, testingWeCom, changingPassword, passwordForm, webhookSettings, barkSettings, emailForm, pushplusForm, weComSettings } = storeToRefs(settingsStore)
const activeNotifyTab = ref('telegram')
const notifyChannelLabels = computed<Record<string, string>>(() => ({
  telegram: 'Telegram Bot', feishu: t('settingsMain.notify.channels.feishu'), weixin: t('settingsMain.notify.channels.weixin'), 'wecom-bot': t('settingsMain.notify.channels.wecomBot'), qq: 'QQ Bot',
  bark: 'Bark', email: 'Email', pushplus: 'Pushplus', webhook: 'Webhook', wecom: t('settingsMain.notify.channels.wecom'),
}))
// The WeCom Bot tab id differs from its config key.
const notifyFilterKey = computed(() => (activeNotifyTab.value === 'wecom-bot' ? 'wecom_bot' : activeNotifyTab.value))
const notifyDeviceFilter = computed<string[]>({
  get: () => settingsStore.deviceFilters[notifyFilterKey.value] || [],
  set: (devices) => {
    settingsStore.deviceFilters = { ...settingsStore.deviceFilters, [notifyFilterKey.value]: devices }
  },
})
const openWRTDynamicInterfaces = ref(false)
const loadingSystemSettings = ref(false)
const savingSystemSettings = ref(false)
const passwordStatus = ref<PasswordCredentialStatus | null>(null)
const loadingPasswordStatus = ref(false)
const passwordManagedByEnvironment = computed(() => passwordStatus.value?.management === 'environment')

const sections = [
  { id: 'password-settings', title: 'settingsMain.security.title' },
  { id: 'system-settings', title: 'settingsMain.system.title' },
  { id: 'api-settings', title: 'settingsIntegrations.restApi.title' },
  { id: 'mcp-settings', title: 'settingsIntegrations.mcp.title' },
  { id: 'archive-settings', title: 'settingsIntegrations.webdavArchive.title' },
  { id: 'telegram-call-settings', title: 'telegramCall.title' },
  { id: 'notification-settings', title: 'settingsMain.notify.title' },
] as const

// Bare hash links would leave the settings route in hash-history mode.
function goToSection(id: string) {
  const section = document.getElementById(id)
  section?.focus({ preventScroll: true })
  section?.scrollIntoView({ block: 'start' })
}

const hasValidWebhookURLs = computed(() => {
  if (!Array.isArray(webhookSettings.value.urls)) {
    return false
  }
  return webhookSettings.value.urls.some((u) => String(u || '').trim().length > 0)
})

const hasValidBarkURLs = computed(() => {
  if (!Array.isArray(barkSettings.value.urls)) {
    return false
  }
  return barkSettings.value.urls.some((u) => String(u || '').trim().length > 0)
})

const hasValidEmailConfig = computed(() => {
  return !!(
    emailForm.value.smtp_host &&
    emailForm.value.smtp_port &&
    emailForm.value.username &&
    emailForm.value.password &&
    emailForm.value.from_address &&
    emailForm.value.to_addresses
  )
})

const MAX_WECOM_URLS = 8
const hasValidWeComConfig = computed(() => {
  return Array.isArray(weComSettings.value.urls) &&
    weComSettings.value.urls.some(url => String(url || '').trim()) &&
    !!String(weComSettings.value.payload_template || '').trim()
})


async function changePassword() {
  if (passwordManagedByEnvironment.value) {
    message.warning(t('settingsMain.security.envManagedWarning', { variable: passwordStatus.value?.environment_variable || 'PROXY_WEB_PASSWORD' }))
    return
  }
  if (passwordForm.value.new_password !== passwordForm.value.confirm_password) {
    message.error(t('settingsMain.security.mismatch'))
    return
  }
  
  const result = await settingsStore.changePasswordFromForm()
  if (!result.ok) {
    message.error(result.error.message || t('settingsMain.security.updateFailed'))
    return
  }
  authStore.applyToken(result.data.token)
  passwordStatus.value = result.data.credential
  message.success(t('settingsMain.security.updated'))
  settingsStore.resetPasswordForm()
}

async function loadPasswordStatus() {
  loadingPasswordStatus.value = true
  const result = await systemService.getPasswordStatus()
  loadingPasswordStatus.value = false
  if (!result.ok) {
    passwordStatus.value = null
    message.error(result.error.message || t('settingsMain.security.statusLoadFailed'))
    return
  }
  passwordStatus.value = result.data
}

async function loadSystemInfo() {
  const result = await settingsStore.fetchSystemInfo()
  if (!result.ok) {
    console.error('Failed to read system information', result.error)
  }
}

async function loadSystemSettings() {
  loadingSystemSettings.value = true
  const result = await systemService.getSystemSettings()
  loadingSystemSettings.value = false
  if (!result.ok) {
    message.error(result.error.message || t('settingsMain.system.loadSettingsFailed'))
    return
  }
  openWRTDynamicInterfaces.value = !!result.data.openwrt_dynamic_interfaces
}

async function updateOpenWRTDynamicInterfaces(value: string | number | boolean) {
  const enabled = value === true
  const previous = !enabled
  if (enabled) {
    try {
      await MessageBox.confirm(
        t('settingsMain.openwrt.confirmMessage'),
        t('settingsMain.openwrt.confirmTitle'),
        { confirmButtonText: t('settingsMain.openwrt.enable'), cancelButtonText: t('common.cancel'), type: 'warning' }
      )
    } catch {
      openWRTDynamicInterfaces.value = previous
      return
    }
  }
  savingSystemSettings.value = true
  const result = await systemService.saveSystemSettings({ openwrt_dynamic_interfaces: enabled })
  savingSystemSettings.value = false
  if (!result.ok) {
    openWRTDynamicInterfaces.value = previous
    message.error(result.error.message || t('settingsMain.openwrt.updateFailed'))
    return
  }
  message.success(enabled ? t('settingsMain.openwrt.enabled') : t('settingsMain.openwrt.disabled'))
}

async function loadNotifications() {
  try {
    const result = await settingsStore.fetchNotifications()
    if (!result.ok) throw new Error(result.error.message || t('settingsMain.notify.loadFailed'))
    syncWebhookHeaderRowsFromSettings()
  } catch {
    message.error(t('settingsMain.notify.loadFailed'))
  }
}

async function saveNotifications() {
  try {
    const result = await settingsStore.saveNotificationsFromForms()
    if (!result.ok) throw new Error(result.error.message || t('settingsMain.notify.saveFailed'))
    const applied = result.data.applied
    const warning = result.data.warning
    if (applied === false && warning) {
      message.warning(warning)
    } else {
      message.success(t('settingsMain.notify.saved'))
    }
  } catch (e: unknown) {
    message.error(e instanceof Error ? e.message : t('settingsMain.notify.saveFailed'))
  }
}

async function testWebhookNotification() {
  try {
    const result = await settingsStore.testWebhookFromForm()
    if (!result.ok) {
      throw new Error(result.error.message || t('settingsMain.notify.webhook.testFailed'))
    }
    const data = result.data
    if (data.ok) {
      message.success(data.message || t('settingsMain.notify.testSent'))
      return
    }
    if (Array.isArray(data.failed_urls) && data.failed_urls.length > 0) {
      message.error(`${data.message}\n${t('settingsMain.notify.failedUrls', { urls: data.failed_urls.join(', ') })}`)
      return
    }
    message.error(data.message || t('settingsMain.notify.webhook.testFailed'))
  } catch (e: unknown) {
    message.error(e instanceof Error ? e.message : t('settingsMain.notify.webhook.testFailed'))
  }
}

function addWebhookUrl() {
  if (!webhookSettings.value.urls) {
     webhookSettings.value.urls = []
  }
  webhookSettings.value.urls.push('')
}

function removeWebhookUrl(index: number) {
  webhookSettings.value.urls.splice(index, 1)
}

// 自定义请求头以「行」形式编辑（rows 为唯一编辑源），保存时单向回写为 map。
// 受保护的系统头由后端强制覆盖。
const PROTECTED_WEBHOOK_HEADERS = new Set(['content-type', 'x-hideck-signature'])
// 常用请求头预设，下拉可选；filterable + allow-create 也允许自行输入其它名称
const COMMON_WEBHOOK_HEADERS = [
  'Authorization',
  'X-Api-Key',
  'X-Auth-Token',
  'X-Webhook-Token',
  'X-Signature',
  'X-Request-Id',
  'Accept',
  'User-Agent'
]
const COMMON_WEBHOOK_HEADER_OPTIONS = COMMON_WEBHOOK_HEADERS.map(name => ({ label: name, value: name }))
const notifyDeviceOptions = computed(() => devicesStore.list.map(device => ({ label: device.name || device.id, value: device.id })))
// 每行带稳定 id，避免用数组下标作 v-for key 时，删除中间行后下拉框复用实例残留选项
let webhookHeaderUid = 0
const webhookHeaderRows = ref<{ id: number; key: string; value: string }[]>([])

// 加载完成后调用，把已保存的 headers map 转换为可编辑的行
function syncWebhookHeaderRowsFromSettings() {
  const headers = webhookSettings.value.headers || {}
  webhookHeaderRows.value = Object.entries(headers).map(([key, value]) => ({
    id: webhookHeaderUid++,
    key,
    value: String(value ?? '')
  }))
}

// 行变化时单向回写为 map（丢弃空 key 与受保护头）。无反向 watch，故不会回环。
watch(
  webhookHeaderRows,
  (rows) => {
    const map: Record<string, string> = {}
    for (const row of rows) {
      const key = String(row.key || '').trim()
      if (!key || PROTECTED_WEBHOOK_HEADERS.has(key.toLowerCase())) continue
      map[key] = String(row.value ?? '')
    }
    webhookSettings.value.headers = map
  },
  { deep: true }
)

function addWebhookHeader() {
  webhookHeaderRows.value.push({ id: webhookHeaderUid++, key: '', value: '' })
}

function removeWebhookHeader(index: number) {
  webhookHeaderRows.value.splice(index, 1)
}

async function testBarkNotification() {
  try {
    const result = await settingsStore.testBarkFromForm()
    if (!result.ok) {
      throw new Error(result.error.message || t('settingsMain.notify.bark.testFailed'))
    }
    const data = result.data
    if (data.ok) {
      message.success(data.message || t('settingsMain.notify.testSent'))
      return
    }
    if (Array.isArray(data.failed_urls) && data.failed_urls.length > 0) {
      message.error(`${data.message}\n${t('settingsMain.notify.failedUrls', { urls: data.failed_urls.join(', ') })}`)
      return
    }
    message.error(data.message || t('settingsMain.notify.bark.testFailed'))
  } catch (e: unknown) {
    message.error(e instanceof Error ? e.message : t('settingsMain.notify.bark.testFailed'))
  }
}

async function testEmailNotification() {
  try {
    const result = await settingsStore.testEmailFromForm()
    if (!result.ok) {
      throw new Error(result.error.message || t('settingsMain.notify.email.testFailed'))
    }
    const data = result.data
    if (data.ok) {
      message.success(data.message || t('settingsMain.notify.email.testSent'))
      return
    }
    message.error(data.message || t('settingsMain.notify.email.testFailed'))
  } catch (e: unknown) {
    message.error(e instanceof Error ? e.message : t('settingsMain.notify.email.testFailed'))
  }
}

async function testWeComNotification() {
  try {
    const result = await settingsStore.testWeComFromForm()
    if (!result.ok) {
      throw new Error(result.error.message || t('settingsMain.notify.wecom.testFailed'))
    }
    const data = result.data
    if (data.ok) {
      message.success(data.message || t('settingsMain.notify.wecom.testSent'))
      return
    }
    const failure = data.failed_count ? t('settingsMain.notify.wecom.failedTargets', { count: data.failed_count }) : ''
    message.error(`${data.message || t('settingsMain.notify.wecom.testFailed')}${failure}`)
  } catch (e: unknown) {
    message.error(e instanceof Error ? e.message : t('settingsMain.notify.wecom.testFailed'))
  }
}

function addWeComUrl() {
  if (weComSettings.value.urls.length >= MAX_WECOM_URLS) return
  weComSettings.value.urls.push('')
}

function removeWeComUrl(index: number) {
  weComSettings.value.urls.splice(index, 1)
}

function addBarkUrl() {
  if (!barkSettings.value.urls) {
     barkSettings.value.urls = []
  }
  barkSettings.value.urls.push('')
}

function removeBarkUrl(index: number) {
  barkSettings.value.urls.splice(index, 1)
}



watch(() => emailForm.value.smtp_port, (newPort) => {
  if (Number(newPort) === 465) {
    emailForm.value.use_ssl = true
  }
})



import { systemService } from '../services/system'

onMounted(() => {
  loadNotifications()
  if (devicesStore.list.length === 0) void devicesStore.fetchList()
  loadSystemInfo()
  loadSystemSettings()
  loadPasswordStatus()
})

</script>

<template>
  <div class="app-page settings-page max-w-[1440px] mx-auto">
    <h1 class="settings-title">{{ t('nav.settings') }}</h1>
    <div class="settings-workspace-shell">
      <nav class="settings-navigation" :aria-label="t('nav.settings')">
        <button
          v-for="section in sections"
          :key="section.id"
          type="button"
          :aria-controls="section.id"
          @click="goToSection(section.id)"
        >{{ t(section.title) }}</button>
      </nav>

    <div class="settings-workspace">
      <!-- Access credentials -->
      <section id="password-settings" class="settings-section" aria-labelledby="settings-security-title" tabindex="-1">
         
         <div class="settings-section-heading">
            <div>
               <h2 id="settings-security-title" class="settings-section-title">{{ t('settingsMain.security.title') }}</h2>
               <p class="text-xs text-[var(--ui-muted)]">{{ t('settingsMain.security.subtitle') }}</p>
            </div>
         </div>

         <div class="password-fields">
             <div v-if="loadingPasswordStatus" class="rounded-[var(--ui-radius-lg)] border border-[var(--ui-border)] bg-[var(--ui-surface-muted)] px-4 py-3 text-sm text-[var(--ui-muted)]">
               {{ t('settingsMain.security.loadingStatus') }}
             </div>
             <div v-else-if="!passwordStatus" class="rounded-[var(--ui-radius-lg)] border border-red-300/60 bg-red-50/80 dark:border-red-500/30 dark:bg-red-500/10 px-4 py-3 text-sm text-red-700 dark:text-red-300">
               {{ t('settingsMain.security.statusUnknown') }}
             </div>
             <div v-else-if="passwordManagedByEnvironment" class="rounded-[var(--ui-radius-lg)] border border-amber-300/60 bg-amber-50/80 dark:border-amber-500/30 dark:bg-amber-500/10 px-4 py-3 text-sm leading-6 text-amber-800 dark:text-amber-200">
               {{ t('settingsMain.security.envManagedPrefix') }} <code>{{ passwordStatus.environment_variable || 'PROXY_WEB_PASSWORD' }}</code>{{ t('settingsMain.security.envManagedSuffix') }}
             </div>
             <div v-else-if="passwordStatus.change_required" class="rounded-[var(--ui-radius-lg)] border border-amber-300/60 bg-amber-50/80 dark:border-amber-500/30 dark:bg-amber-500/10 px-4 py-3 text-sm leading-6 text-amber-800 dark:text-amber-200">
               {{ t('settingsMain.security.changeRequired') }}
             </div>
             <div class="settings-row">
                <label for="settings-current-password">{{ t('settingsMain.security.currentPassword') }}</label>
                <PasswordInput id="settings-current-password" v-model="passwordForm.old_password" autocomplete="current-password" :disabled="!passwordStatus || passwordManagedByEnvironment" placeholder="••••••••" class="h-10" />
             </div>
             <div class="settings-row">
                <label for="settings-new-password">{{ t('settingsMain.security.newPassword') }}</label>
                <PasswordInput id="settings-new-password" v-model="passwordForm.new_password" autocomplete="new-password" :disabled="!passwordStatus || passwordManagedByEnvironment" :placeholder="t('settingsMain.security.newPasswordPlaceholder')" class="h-10" />
             </div>
             <div class="settings-row">
                <label for="settings-confirm-password">{{ t('settingsMain.security.confirmPassword') }}</label>
                <PasswordInput id="settings-confirm-password" v-model="passwordForm.confirm_password" autocomplete="new-password" :disabled="!passwordStatus || passwordManagedByEnvironment" :placeholder="t('settingsMain.security.confirmPasswordPlaceholder')" class="h-10" />
             </div>
             
             <div class="settings-form-actions">
                 <Button :loading="changingPassword" :disabled="!passwordStatus || passwordManagedByEnvironment" size="lg" class="w-full" @click="changePassword">
                   <SaveIcon v-if="!changingPassword" class="size-4" aria-hidden="true" />
                   {{ t('settingsMain.security.submit') }}
                 </Button>
             </div>
         </div>
         <TwoFactorSettings />
      </section>

      <!-- System preferences -->
      <section id="system-settings" class="settings-section" aria-labelledby="settings-system-title" tabindex="-1">

         <div class="settings-section-heading">
            <div>
               <h2 id="settings-system-title" class="settings-section-title">{{ t('settingsMain.system.title') }}</h2>
               <p class="text-xs text-[var(--ui-muted)]">{{ t('settingsMain.system.subtitle') }}</p>
            </div>
         </div>

         <div class="system-fields">
            <div class="system-row">
              <FieldRow
                :label="t('settingsMain.system.buildTime')"
                :value="formatDeviceDateTime(systemInfo.build_time, { fallback: systemInfo.build_time })"
                monospace
              />
            </div>
            <div class="system-row">
              <FieldRow :label="t('settingsMain.system.configPath')" :value="systemInfo.config" monospace copyable />
            </div>
            <div class="system-row">
              <FieldRow :label="t('settingsMain.system.homepage')" value="https://github.com/dohun0310/hideck" monospace copyable />
            </div>
            <div class="settings-row system-row">
              <div class="min-w-0">
                <div class="text-sm font-bold text-[var(--ui-text)]">{{ t('theme.label') }}</div>
                <div class="text-xs text-[var(--ui-muted)]">{{ t('theme.hint') }}</div>
              </div>
              <ToggleGroup
                :model-value="themePreference"
                type="single"
                variant="outline"
                required
                :aria-label="t('theme.label')"
                @update:model-value="(value: unknown) => setThemePreference(value as ThemePreference)"
              >
                <ToggleGroupItem v-for="option in themeOptions" :key="option.value" :value="option.value">{{ option.label }}</ToggleGroupItem>
              </ToggleGroup>
            </div>
            <div class="settings-row system-row">
              <div class="min-w-0">
                <div class="text-sm font-bold text-[var(--ui-text)]">{{ t('locale.label') }}</div>
                <div class="text-xs text-[var(--ui-muted)]">{{ t('locale.hint') }}</div>
              </div>
              <ToggleGroup
                :model-value="locale"
                type="single"
                variant="outline"
                required
                :aria-label="t('locale.label')"
                @update:model-value="(value: unknown) => setLocale(String(value) as AppLocale)"
              >
                <ToggleGroupItem value="ko">{{ t('locale.ko') }}</ToggleGroupItem>
                <ToggleGroupItem value="en">{{ t('locale.en') }}</ToggleGroupItem>
              </ToggleGroup>
            </div>
            <div class="settings-row system-row">
              <div class="min-w-0">
                <div class="text-sm font-bold text-[var(--ui-text)]">{{ t('settingsMain.openwrt.title') }}</div>
                <div class="text-xs text-[var(--ui-muted)]">netifd</div>
              </div>
              <Switch
                :model-value="openWRTDynamicInterfaces"
                :loading="loadingSystemSettings || savingSystemSettings"
                :disabled="loadingSystemSettings || savingSystemSettings"
                :aria-label="t('settingsMain.openwrt.title')"
                @update:model-value="(value: boolean) => { openWRTDynamicInterfaces = value; updateOpenWRTDynamicInterfaces(value) }"
              />
            </div>
            <div class="system-row">
              <AutoAnswerSettings />
            </div>
         </div>
      </section>

      <section id="api-settings" class="settings-section" aria-labelledby="api-settings-title" tabindex="-1">
        <RestApiSettings :docs-url="systemInfo.docs?.swagger_ui || ''" />
      </section>

      <section id="mcp-settings" class="settings-section" aria-labelledby="mcp-settings-title" tabindex="-1">
        <McpSettings />
      </section>

      <section id="archive-settings" class="settings-section" aria-labelledby="webdav-archive-title" tabindex="-1">
        <WebDAVArchiveSettings />
      </section>

      <section id="telegram-call-settings" class="settings-section" aria-labelledby="telegram-call-title" tabindex="-1">
        <TelegramCallSettings />
      </section>

      <section id="notification-settings" class="settings-section notify-card" aria-labelledby="settings-notifications-title" tabindex="-1">
         <div class="settings-section-heading settings-notify-heading">
            <div class="flex items-center gap-3">
               <div>
                  <h2 id="settings-notifications-title" class="settings-section-title">{{ t('settingsMain.notify.title') }}</h2>
                  <p class="text-xs text-[var(--ui-muted)]">{{ t('settingsMain.notify.subtitle') }}</p>
               </div>
            </div>
            <Button :loading="savingNotifications" :disabled="loadingNotifications" @click="saveNotifications">
              <SaveIcon v-if="!savingNotifications" class="size-4" aria-hidden="true" />
              {{ t('settingsMain.notify.save') }}
            </Button>
         </div>

         <div v-if="loadingNotifications" class="p-6 text-sm text-[var(--ui-muted)]">{{ t('settingsMain.notify.loading') }}</div>

         <div v-else class="w-full overflow-hidden">
            <Tabs v-model="activeNotifyTab" :unmount-on-hide="false" class="settings-notify-tabs">
              <TabsList variant="line" class="settings-notify-tablist max-w-full justify-start overflow-x-auto overflow-y-hidden group-data-[orientation=horizontal]/tabs:h-auto">
                <TabsTrigger value="telegram" class="settings-notify-tab">Telegram Bot</TabsTrigger>
                <TabsTrigger value="feishu" class="settings-notify-tab">{{ t('settingsMain.notify.channels.feishu') }}</TabsTrigger>
                <TabsTrigger value="weixin" class="settings-notify-tab">
                  <span class="inline-flex items-center gap-2" :aria-label="t('settingsMain.notify.weixinAria')">
                    <span>{{ t('settingsMain.notify.channels.weixin') }}</span>
                    <span class="rounded-[var(--ui-radius-sm)] border border-amber-500/40 bg-amber-500/10 px-1.5 py-0.5 text-xs font-semibold leading-none text-amber-700 dark:text-amber-300">
                      {{ t('settingsMain.notify.sessionBadge') }}
                    </span>
                  </span>
                </TabsTrigger>
                <TabsTrigger value="wecom-bot" class="settings-notify-tab">{{ t('settingsMain.notify.channels.wecomBot') }}</TabsTrigger>
                <TabsTrigger value="qq" class="settings-notify-tab">QQ Bot</TabsTrigger>
                <TabsTrigger value="bark" class="settings-notify-tab">Bark</TabsTrigger>
                <TabsTrigger value="email" class="settings-notify-tab">Email</TabsTrigger>
                <TabsTrigger value="pushplus" class="settings-notify-tab">Pushplus</TabsTrigger>
                <TabsTrigger value="webhook" class="settings-notify-tab">Webhook</TabsTrigger>
                <TabsTrigger value="wecom" class="settings-notify-tab">{{ t('settingsMain.notify.channels.wecom') }}</TabsTrigger>
              </TabsList>
              <!-- Telegram -->
              <TabsContent value="telegram" class="pt-2">
                <TelegramNotificationTab />
              </TabsContent>

              <TabsContent value="feishu" class="pt-2">
                <FeishuNotificationTab />
              </TabsContent>

              <TabsContent value="weixin" class="pt-2">
                <WeixinNotificationTab />
              </TabsContent>

              <TabsContent value="wecom-bot" class="pt-2">
                <WeComBotNotificationTab />
              </TabsContent>

              <TabsContent value="qq" class="pt-2">
                <QQNotificationTab />
              </TabsContent>

                            <!-- Bark -->
              <TabsContent value="bark" class="pt-2">
                <div class="flex items-center justify-between mb-4">
                  <div class="flex items-center gap-2">
                    <div class="font-bold text-[var(--ui-text)]">{{ t('settingsMain.notify.bark.enable') }}</div>
                  </div>
                  <div class="flex items-center gap-2">
                    <Button
                      variant="outline"
                      size="sm"
                      :loading="testingBark"
                      :disabled="!barkSettings.enabled || !hasValidBarkURLs"
                      @click="testBarkNotification"
                    >
                      {{ t('settingsMain.notify.test') }}
                    </Button>
                    <Switch v-model="barkSettings.enabled" :aria-label="t('settingsMain.notify.bark.enable')" />
                  </div>
                </div>

                <div class="space-y-4">
                  <div class="space-y-2">
                    <div class="flex items-center justify-between">
                      <label class="text-xs font-bold text-[var(--ui-muted)] uppercase tracking-wider">{{ t('settingsMain.notify.targetUrls') }}</label>
                      <Button variant="outline" size="sm" :disabled="!barkSettings.enabled" @click="addBarkUrl">
                         <PlusIcon class="size-4" aria-hidden="true" />
                         {{ t('settingsMain.notify.addUrl') }}
                      </Button>
                    </div>
                    
                    <div v-if="barkSettings.urls && barkSettings.urls.length === 0" class="text-xs text-[var(--ui-muted)] py-2 border border-dashed border-[var(--ui-border)] rounded-[var(--ui-radius-lg)] text-center bg-[var(--ui-surface-muted)]">
                      {{ t('settingsMain.notify.bark.emptyUrls') }}
                    </div>

                    <div v-for="(url, index) in barkSettings.urls" :key="index" class="flex items-center gap-2">
                       <Input v-model="barkSettings.urls[index]" :disabled="!barkSettings.enabled" placeholder="https://api.day.app/YOUR_KEY/" class="min-w-0 flex-1" />
                       <Button variant="outline" size="icon" class="text-destructive" :disabled="!barkSettings.enabled" @click="removeBarkUrl(index)">
                          <Trash2Icon class="size-4" aria-hidden="true" />
                       </Button>
                    </div>
                  </div>

                  <div class="space-y-1">
                    <label for="settings-bark-group" class="text-xs font-bold text-[var(--ui-muted)] uppercase tracking-wider">{{ t('settingsMain.notify.bark.group') }}</label>
                    <Input id="settings-bark-group" v-model="barkSettings.group" :disabled="!barkSettings.enabled" :placeholder="t('settingsMain.notify.bark.groupPlaceholder')" />
                    <div class="text-[10px] text-[var(--ui-muted)] mt-1">{{ t('settingsMain.notify.bark.groupHint') }}</div>
                  </div>

                  <div class="space-y-1">
                    <label for="settings-bark-level" class="text-xs font-bold text-[var(--ui-muted)] uppercase tracking-wider">{{ t('settingsMain.notify.bark.level') }}</label>
                    <Select v-model="barkSettings.level" :disabled="!barkSettings.enabled">
                      <SelectTrigger id="settings-bark-level" class="w-full">
                        <SelectValue :placeholder="t('settingsMain.notify.bark.levelPlaceholder')" />
                      </SelectTrigger>
                      <SelectContent>
                        <SelectItem value="timeSensitive">{{ t('settingsMain.notify.bark.levelTimeSensitive') }}</SelectItem>
                        <SelectItem value="active">{{ t('settingsMain.notify.bark.levelActive') }}</SelectItem>
                        <SelectItem value="passive">{{ t('settingsMain.notify.bark.levelPassive') }}</SelectItem>
                      </SelectContent>
                    </Select>
                    <div class="text-[10px] text-[var(--ui-muted)] mt-1">{{ t('settingsMain.notify.bark.levelHint') }}</div>
                  </div>

                  <div class="space-y-1">
                    <label for="settings-bark-icon" class="text-xs font-bold text-[var(--ui-muted)] uppercase tracking-wider">{{ t('settingsMain.notify.bark.icon') }}</label>
                    <Input id="settings-bark-icon" v-model="barkSettings.icon" :disabled="!barkSettings.enabled" :placeholder="t('settingsMain.notify.bark.iconPlaceholder')" />
                  </div>
                </div>
              </TabsContent>

              <!-- Email -->
              <TabsContent value="email" class="pt-2">
                <div class="flex items-center justify-between mb-4">
                  <div class="flex items-center gap-2">
                    <div class="font-bold text-[var(--ui-text)]">{{ t('settingsMain.notify.email.enable') }}</div>
                  </div>
                  <div class="flex items-center gap-2">
                    <Button
                      variant="outline"
                      size="sm"
                      :loading="testingEmail"
                      :disabled="!emailForm.enabled || !hasValidEmailConfig"
                      @click="testEmailNotification"
                    >
                      {{ t('settingsMain.notify.test') }}
                    </Button>
                    <Switch v-model="emailForm.enabled" :aria-label="t('settingsMain.notify.email.enable')" />
                  </div>
                </div>

                <div class="space-y-4">
                  <div class="grid grid-cols-1 sm:grid-cols-10 gap-4">
                    <div class="space-y-1 sm:col-span-5">
                      <label for="settings-email-smtp-host" class="text-xs font-bold text-[var(--ui-muted)] uppercase tracking-wider">{{ t('settingsMain.notify.email.smtpHost') }}</label>
                      <Input id="settings-email-smtp-host" v-model="emailForm.smtp_host" :disabled="!emailForm.enabled" placeholder="smtp.example.com" />
                    </div>
                    <div class="space-y-1 sm:col-span-3">
                      <label for="settings-email-smtp-port" class="text-xs font-bold text-[var(--ui-muted)] uppercase tracking-wider">{{ t('settingsMain.notify.email.smtpPort') }}</label>
                      <Input id="settings-email-smtp-port" v-model="emailForm.smtp_port" :disabled="!emailForm.enabled" type="number" inputmode="numeric" placeholder="465 / 587" />
                    </div>
                    <div class="space-y-1 sm:col-span-2">
                      <label for="settings-email-use-ssl" class="text-xs font-bold text-[var(--ui-muted)] uppercase tracking-wider block">{{ t('settingsMain.notify.email.useSsl') }} </label>
                      <div class="h-9 flex items-center">
                        <Switch id="settings-email-use-ssl" v-model="emailForm.use_ssl" :disabled="!emailForm.enabled" />
                      </div>
                    </div>
                  </div>
                  <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
                    <div class="space-y-1">
                      <label for="settings-email-username" class="text-xs font-bold text-[var(--ui-muted)] uppercase tracking-wider">{{ t('settingsMain.notify.email.username') }}</label>
                      <Input id="settings-email-username" v-model="emailForm.username" :disabled="!emailForm.enabled" :placeholder="t('settingsMain.notify.email.usernamePlaceholder')" />
                    </div>
                    <div class="space-y-1">
                      <label for="settings-email-password" class="text-xs font-bold text-[var(--ui-muted)] uppercase tracking-wider">{{ t('settingsMain.notify.email.password') }}</label>
                      <PasswordInput id="settings-email-password" v-model="emailForm.password" :disabled="!emailForm.enabled" :placeholder="t('settingsMain.notify.email.passwordPlaceholder')" />
                    </div>
                  </div>
                  <div class="space-y-1">
                    <label for="settings-email-from" class="text-xs font-bold text-[var(--ui-muted)] uppercase tracking-wider">{{ t('settingsMain.notify.email.from') }}</label>
                    <Input id="settings-email-from" v-model="emailForm.from_address" :disabled="!emailForm.enabled" :placeholder="t('settingsMain.notify.email.fromPlaceholder')" />
                  </div>
                  <div class="space-y-1">
                    <label for="settings-email-to" class="text-xs font-bold text-[var(--ui-muted)] uppercase tracking-wider">{{ t('settingsMain.notify.email.to') }}</label>
                    <Input id="settings-email-to" v-model="emailForm.to_addresses" :disabled="!emailForm.enabled" :placeholder="t('settingsMain.notify.email.toPlaceholder')" />
                  </div>
                </div>
              </TabsContent>

              <!-- Pushplus -->
              <TabsContent value="pushplus" class="pt-2">
                <div class="flex items-center justify-between mb-4">
                  <div class="flex items-center gap-2">
                    <div class="font-bold text-[var(--ui-text)]">{{ t('settingsMain.notify.pushplus.enable') }}</div>
                  </div>
                  <Switch v-model="pushplusForm.enabled" :aria-label="t('settingsMain.notify.pushplus.enable')" />
                </div>

                <div class="space-y-4">
                  <div class="space-y-1">
                    <label for="settings-pushplus-token" class="text-xs font-bold text-[var(--ui-muted)] uppercase tracking-wider">Token</label>
                    <Input id="settings-pushplus-token" v-model="pushplusForm.token" :disabled="!pushplusForm.enabled" :placeholder="t('settingsMain.notify.pushplus.tokenPlaceholder')" />
                  </div>
                  <div class="space-y-1">
                    <label for="settings-pushplus-topic" class="text-xs font-bold text-[var(--ui-muted)] uppercase tracking-wider">{{ t('settingsMain.notify.pushplus.topic') }}</label>
                    <Input id="settings-pushplus-topic" v-model="pushplusForm.topic" :disabled="!pushplusForm.enabled" :placeholder="t('settingsMain.notify.pushplus.topicPlaceholder')" />
                  </div>
                  <div class="space-y-1">
                    <label for="settings-pushplus-channel" class="text-xs font-bold text-[var(--ui-muted)] uppercase tracking-wider">{{ t('settingsMain.notify.pushplus.channel') }}</label>
                    <Select v-model="pushplusForm.channel" :disabled="!pushplusForm.enabled">
                      <SelectTrigger id="settings-pushplus-channel" class="w-full">
                        <SelectValue :placeholder="t('settingsMain.notify.pushplus.channelPlaceholder')" />
                      </SelectTrigger>
                      <SelectContent>
                        <SelectItem value="wechat">{{ t('settingsMain.notify.pushplus.channelWechat') }}</SelectItem>
                        <SelectItem value="webhook">Webhook (webhook)</SelectItem>
                        <SelectItem value="cp">{{ t('settingsMain.notify.pushplus.channelCp') }}</SelectItem>
                        <SelectItem value="mail">{{ t('settingsMain.notify.pushplus.channelMail') }}</SelectItem>
                      </SelectContent>
                    </Select>
                  </div>
                </div>
              </TabsContent>

              <!-- Webhook -->
              <TabsContent value="webhook" class="pt-2">
                <div class="flex items-center justify-between mb-4">
                  <div class="flex items-center gap-2">
                    <div class="font-bold text-[var(--ui-text)]">{{ t('settingsMain.notify.webhook.enable') }}</div>
                  </div>
                  <div class="flex items-center gap-2">
                    <Button
                      variant="outline"
                      size="sm"
                      :loading="testingWebhook"
                      :disabled="!webhookSettings.enabled || !hasValidWebhookURLs"
                      @click="testWebhookNotification"
                    >
                      {{ t('settingsMain.notify.test') }}
                    </Button>
                    <Switch v-model="webhookSettings.enabled" :aria-label="t('settingsMain.notify.webhook.enable')" />
                  </div>
                </div>

                <div class="space-y-4">
                  <div class="space-y-2">
                    <div class="flex items-center justify-between">
                      <label class="text-xs font-bold text-[var(--ui-muted)] uppercase tracking-wider">{{ t('settingsMain.notify.targetUrls') }}</label>
                      <Button variant="outline" size="sm" :disabled="!webhookSettings.enabled" @click="addWebhookUrl">
                         <PlusIcon class="size-4" aria-hidden="true" />
                         {{ t('settingsMain.notify.addUrl') }}
                      </Button>
                    </div>
                    
                    <div v-if="webhookSettings.urls && webhookSettings.urls.length === 0" class="text-xs text-[var(--ui-muted)] py-2 border border-dashed border-[var(--ui-border)] rounded-[var(--ui-radius-lg)] text-center bg-[var(--ui-surface-muted)]">
                      {{ t('settingsMain.notify.webhook.emptyUrls') }}
                    </div>

                    <div v-for="(url, index) in webhookSettings.urls" :key="index" class="flex items-center gap-2">
                       <Input v-model="webhookSettings.urls[index]" :disabled="!webhookSettings.enabled" placeholder="https://..." class="min-w-0 flex-1" />
                       <Button variant="outline" size="icon" class="text-destructive" :disabled="!webhookSettings.enabled" @click="removeWebhookUrl(index)">
                          <Trash2Icon class="size-4" aria-hidden="true" />
                       </Button>
                    </div>
                  </div>

                  <div class="space-y-1">
                    <label for="settings-webhook-secret" class="text-xs font-bold text-[var(--ui-muted)] uppercase tracking-wider">{{ t('settingsMain.notify.webhook.secret') }}</label>
                    <Input id="settings-webhook-secret" v-model="webhookSettings.secret" :disabled="!webhookSettings.enabled" :placeholder="t('settingsMain.notify.webhook.secretPlaceholder')" />
                    <div class="text-[10px] text-[var(--ui-muted)] mt-1">{{ t('settingsMain.notify.webhook.secretHint') }}</div>
                  </div>

                  <div class="space-y-2">
                    <div class="flex items-center justify-between">
                      <label class="text-xs font-bold text-[var(--ui-muted)] uppercase tracking-wider">{{ t('settingsMain.notify.webhook.headers') }}</label>
                      <Button variant="outline" size="sm" :disabled="!webhookSettings.enabled" @click="addWebhookHeader">
                        <PlusIcon class="size-4" aria-hidden="true" />
                        {{ t('settingsMain.notify.webhook.addHeader') }}
                      </Button>
                    </div>

                    <div v-if="webhookHeaderRows.length === 0" class="text-xs text-[var(--ui-muted)] py-2 border border-dashed border-[var(--ui-border)] rounded-[var(--ui-radius-lg)] text-center bg-[var(--ui-surface-muted)]">
                      {{ t('settingsMain.notify.webhook.emptyHeaders') }}
                    </div>

                    <div v-for="(row, index) in webhookHeaderRows" :key="row.id" class="flex items-center gap-2">
                      <ComboboxSelect
                        v-model="row.key"
                        :options="COMMON_WEBHOOK_HEADER_OPTIONS"
                        :disabled="!webhookSettings.enabled"
                        allow-create
                        :placeholder="t('settingsMain.notify.webhook.headerNamePlaceholder')"
                        class="min-w-0 flex-1"
                      />
                      <Input v-model="row.value" :disabled="!webhookSettings.enabled" :placeholder="t('settingsMain.notify.webhook.headerValuePlaceholder')" class="min-w-0 flex-1" />
                      <Button variant="outline" size="icon" class="text-destructive" :disabled="!webhookSettings.enabled" @click="removeWebhookHeader(index)">
                        <Trash2Icon class="size-4" aria-hidden="true" />
                      </Button>
                    </div>
                    <div class="text-[10px] text-[var(--ui-muted)] mt-1">
                      {{ t('settingsMain.notify.webhook.reservedHeaders') }}
                    </div>
                  </div>

                  <div class="space-y-1">
                    <label for="settings-webhook-text-template" class="text-xs font-bold text-[var(--ui-muted)] uppercase tracking-wider">{{ t('settingsMain.notify.webhook.textTemplate') }}</label>
                    <Textarea
                      id="settings-webhook-text-template"
                      v-model="webhookSettings.text_template"
                      :disabled="!webhookSettings.enabled"
                      :rows="2"
                      placeholder="{{device_label}} {{text}}"
                      class="min-h-0 field-sizing-fixed resize-y"
                    />
                    <div class="text-[10px] text-[var(--ui-muted)] mt-1">
                      {{ t('settingsMain.notify.webhook.textTemplateHintPrefix') }}<code v-pre>{{text}}</code>, <code v-pre>{{event}}</code>, <code v-pre>{{timestamp}}</code>, <code v-pre>{{device_id}}</code>, <code v-pre>{{device_name}}</code>, <code v-pre>{{device_label}}</code>, <code v-pre>{{local_number}}</code>{{ t('settingsMain.notify.webhook.textTemplateHintSuffix') }}
                    </div>
                  </div>

                  <div class="space-y-1">
                    <label for="settings-webhook-payload-template" class="text-xs font-bold text-[var(--ui-muted)] uppercase tracking-wider">{{ t('settingsMain.notify.webhook.payloadTemplate') }}</label>
                    <Textarea
                      id="settings-webhook-payload-template"
                      v-model="webhookSettings.payload_template"
                      :disabled="!webhookSettings.enabled"
                      :rows="7"
                      :placeholder="t('settingsMain.notify.webhook.payloadPlaceholder')"
                      class="min-h-0 field-sizing-fixed resize-y font-mono"
                    />
                    <div class="text-xs leading-relaxed text-[var(--ui-muted)] mt-1">
                      {{ t('settingsMain.notify.webhook.payloadHintPrefix') }}
                      <code v-pre>{"title":{{title}},"desp":{{message}}}</code>.
                      {{ t('settingsMain.notify.webhook.payloadHintSupports') }} <code v-pre>{{title}}</code>, <code v-pre>{{message}}</code>, <code v-pre>{{event}}</code>, <code v-pre>{{timestamp}}</code>, <code v-pre>{{content}}</code>, <code v-pre>{{number}}</code>, <code v-pre>{{local_number}}</code>, <code v-pre>{{device_id}}</code>{{ t('settingsMain.notify.webhook.payloadHintAnd') }}<code v-pre>{{device_label}}</code>.
                    </div>
                  </div>
                  
                  <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
                    <div class="space-y-1">
                      <label for="settings-webhook-timeout" class="text-xs font-bold text-[var(--ui-muted)] uppercase tracking-wider">{{ t('settingsMain.notify.webhook.timeout') }}</label>
                      <NumberField id="settings-webhook-timeout" v-model="webhookSettings.timeout_ms" :min="1000" :max="60000" :disabled="!webhookSettings.enabled" class="w-full" />
                    </div>
                    <div class="space-y-1">
                      <label for="settings-webhook-retry-max" class="text-xs font-bold text-[var(--ui-muted)] uppercase tracking-wider">{{ t('settingsMain.notify.webhook.retryMax') }}</label>
                      <NumberField id="settings-webhook-retry-max" v-model="webhookSettings.retry_max" :min="0" :max="10" :disabled="!webhookSettings.enabled" class="w-full" />
                    </div>
                  </div>
                </div>
              </TabsContent>

              <!-- 企业微信消息推送 -->
              <TabsContent value="wecom" class="pt-2">
                <div class="flex items-center justify-between gap-3 mb-4">
                  <div class="font-bold text-[var(--ui-text)]">{{ t('settingsMain.notify.wecom.enable') }}</div>
                  <div class="flex items-center gap-2">
                    <Button
                      variant="outline"
                      size="sm"
                      :loading="testingWeCom"
                      :disabled="!weComSettings.enabled || !hasValidWeComConfig"
                      @click="testWeComNotification"
                    >
                      {{ t('settingsMain.notify.test') }}
                    </Button>
                    <Switch v-model="weComSettings.enabled" :aria-label="t('settingsMain.notify.wecom.enable')" />
                  </div>
                </div>

                <div class="space-y-4">
                  <div class="space-y-2">
                    <div class="flex items-center justify-between gap-3">
                      <label class="text-xs font-bold text-[var(--ui-muted)] uppercase tracking-wider">Webhook URLs</label>
                      <Button
                        variant="outline"
                        size="sm"
                        :disabled="!weComSettings.enabled || weComSettings.urls.length >= MAX_WECOM_URLS"
                        @click="addWeComUrl"
                      >
                        <PlusIcon class="size-4" aria-hidden="true" />
                        {{ t('settingsMain.notify.addUrl') }}
                      </Button>
                    </div>
                    <div v-if="weComSettings.urls.length === 0" class="text-xs text-[var(--ui-muted)] py-2 border border-dashed border-[var(--ui-border)] rounded-[var(--ui-radius-lg)] text-center bg-[var(--ui-surface-muted)]">
                      {{ t('settingsMain.notify.wecom.emptyUrls') }}
                    </div>
                    <div v-for="(_, index) in weComSettings.urls" :key="index" class="flex items-center gap-2">
                      <PasswordInput
                        v-model="weComSettings.urls[index]"
                        :disabled="!weComSettings.enabled"
                        placeholder="https://qyapi.weixin.qq.com/cgi-bin/webhook/send?key=..."
                        class="min-w-0 flex-1"
                      />
                      <Button variant="outline" size="icon" class="text-destructive" :disabled="!weComSettings.enabled" :aria-label="t('settingsMain.notify.wecom.deleteUrl')" @click="removeWeComUrl(index)">
                        <Trash2Icon class="size-4" aria-hidden="true" />
                      </Button>
                    </div>
                  </div>

                  <div class="space-y-1">
                    <label for="settings-wecom-payload-template" class="text-xs font-bold text-[var(--ui-muted)] uppercase tracking-wider">{{ t('settingsMain.notify.webhook.payloadTemplate') }}</label>
                    <Textarea
                      id="settings-wecom-payload-template"
                      v-model="weComSettings.payload_template"
                      :disabled="!weComSettings.enabled"
                      :rows="12"
                      class="wecom-template-input min-h-0 field-sizing-fixed resize-y font-mono text-xs md:text-xs"
                    />
                    <div class="text-[10px] text-[var(--ui-muted)] mt-1">
                      {{ t('settingsMain.notify.wecom.payloadHintPrefix') }} <code v-pre>{{event}}</code>, <code v-pre>{{title}}</code>, <code v-pre>{{message}}</code>, <code v-pre>{{timestamp}}</code>, <code v-pre>{{content}}</code>, <code v-pre>{{number}}</code>, <code v-pre>{{local_number}}</code>, <code v-pre>{{device_id}}</code>, <code v-pre>{{device_name}}</code>, <code v-pre>{{device_label}}</code>, <code v-pre>{{time}}</code>.
                    </div>
                  </div>
                </div>
              </TabsContent>
            </Tabs>
            <div class="mt-4 space-y-2">
              <label for="settings-notify-device-filter" class="text-xs font-bold text-[var(--ui-muted)] uppercase tracking-wider">{{ t('settingsMain.notify.deviceFilterLabel', { channel: notifyChannelLabels[activeNotifyTab] || activeNotifyTab }) }}</label>
              <ComboboxSelect
                id="settings-notify-device-filter"
                v-model="notifyDeviceFilter"
                :options="notifyDeviceOptions"
                multiple
                clearable
                class="w-full"
                :placeholder="t('settingsMain.notify.allDevices')"
              />
              <div class="text-[10px] text-[var(--ui-muted)]">{{ t('settingsMain.notify.deviceFilterHint') }}</div>
            </div>
         </div>
      </section>
    </div>
    </div>
  </div>
</template>

<style scoped>
.settings-title {
  margin: 0 0 18px;
  color: var(--ui-text);
  font-size: var(--ui-font-page-title);
  font-weight: var(--ui-font-weight-title);
}
.settings-workspace-shell {
  display: grid;
  grid-template-columns: 180px minmax(0, 1fr);
  align-items: start;
  gap: 24px;
}
.settings-navigation {
  display: flex;
  flex-direction: column;
  border-inline-end: 1px solid var(--ui-border);
  padding-inline-end: 12px;
}
.settings-navigation button {
  min-height: 44px;
  padding: 6px 12px;
  text-align: start;
  color: var(--ui-text);
  overflow-wrap: anywhere;
}
.settings-navigation button:hover { background: var(--ui-surface-muted); }
.settings-navigation button:focus-visible,
.settings-section:focus-visible { outline: 2px solid var(--ui-primary); outline-offset: -2px; }
.settings-section { min-width: 0; padding: 18px 0 24px; scroll-margin-block-start: 16px; border-top: 1px solid var(--ui-border); }
.settings-section-heading { margin-bottom: 12px; }
.settings-section-title { margin: 0 0 4px; color: var(--ui-text); font-size: var(--ui-font-title); font-weight: var(--ui-font-weight-title); }
.settings-notify-heading { display: flex; align-items: flex-start; justify-content: space-between; flex-wrap: wrap; gap: 12px; }
.password-fields { display: grid; gap: 10px; max-width: 660px; }
.settings-row { display: grid; grid-template-columns: minmax(0, 1fr) minmax(0, 1fr); align-items: center; gap: 8px 20px; }
.settings-row > [data-slot="toggle-group"], .settings-row > [data-slot="switch"] { justify-self: end; }
.settings-form-actions { display: flex; justify-content: flex-end; padding-block-start: 4px; }
.system-row { padding-block: 10px; border-bottom: 1px solid var(--ui-border-muted); }
.system-row:last-child { border: 0; }
.system-row :deep(.field-row) { min-width: 0; }
.settings-page label { color: var(--ui-text-muted); letter-spacing: 0; }
.settings-notify-tab { min-height: 44px; }

@media (max-width: 760px) {
  .settings-workspace-shell { grid-template-columns: minmax(0, 1fr); gap: 8px; }
  .settings-navigation { flex-direction: row; flex-wrap: wrap; border-inline-end: 0; padding: 0; }
}
@media (max-width: 540px) {
  .settings-row { grid-template-columns: minmax(0, 1fr); }
  .settings-row > [data-slot="toggle-group"], .settings-row > [data-slot="switch"] { justify-self: start; }
}
</style>
