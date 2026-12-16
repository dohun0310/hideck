<script setup lang="ts">
import { computed, defineAsyncComponent, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import { RouterLink, useRouter, useRoute } from 'vue-router'
import { useAuthStore } from '../stores/auth'
import { usePhoneStore } from '../stores/phone'
import { Expand, Fold } from '@element-plus/icons-vue'
import LoadingScreen from '../components/LoadingScreen.vue'
import ErrorBoundary from '../components/ErrorBoundary.vue'
import SwitchDark from '../components/SwitchDark.vue'
import { t, useLocale } from '../i18n'
import { nextLocale } from '../utils/locale'
import PhoneCallBar from '../components/PhoneCallBar.vue'
import SmsNotificationCenter from '../components/sms/SmsNotificationCenter.vue'
import { debugCollector } from '../debug/collector'
import {
  Mail24Regular,
  Settings24Regular,
  SignOut24Regular,
  Board24Regular,
  Phone24Regular,
  Globe24Regular,
  DocumentText24Regular,
  Chat24Regular,
  CalendarClock24Regular,
  Dialpad24Regular
} from '@vicons/fluent'


const router = useRouter()
const route = useRoute()
const auth = useAuthStore()
const phone = usePhoneStore()
const mobileQuery = window.matchMedia('(max-width: 820px)')
const collapsed = ref(localStorage.getItem('sidebar_collapsed') === '1')
const isMobile = ref(mobileQuery.matches)
const mainContent = ref<HTMLElement | null>(null)
const navToggle = ref<HTMLButtonElement | null>(null)
let focusPageAfterDrawer = false
const drawerOpen = ref(false)
const debugOpen = ref(false)
const DebugPanel = defineAsyncComponent(() => import('../components/DebugPanel.vue'))

const { locale, setLocale } = useLocale()
const localeHint = computed(() => (locale.value === 'en' ? t('locale.switchToKo') : t('locale.switchToEn')))
const localeMark = computed(() => (locale.value === 'en' ? '한' : 'EN'))
function toggleLocale() {
  setLocale(nextLocale(locale.value))
}
const menuItems = computed(() => [
  { index: '/', label: t('nav.dashboard'), icon: Board24Regular },
  { index: '/devices', label: t('nav.devices'), icon: Phone24Regular },
  { index: '/phone', label: t('nav.phone'), icon: Dialpad24Regular },
  { index: '/proxy', label: t('nav.proxy'), icon: Globe24Regular },
  { index: '/sms', label: t('nav.sms'), icon: Mail24Regular },
  { index: '/commands', label: t('nav.commands'), icon: Chat24Regular },
  { index: '/automatic-tasks', label: t('nav.tasks'), icon: CalendarClock24Regular },
  { index: '/logs', label: t('nav.logs'), icon: DocumentText24Regular },
  { index: '/settings', label: t('nav.settings'), icon: Settings24Regular }
])
const mobileMenuItems = computed(() => menuItems.value.filter((item) => ['/', '/phone', '/devices', '/sms', '/commands'].includes(item.index)))
const activeMenuItem = computed(() => menuItems.value.find((item) => item.index === route.path))
const navToggleLabel = computed(() => isMobile.value ? t('nav.openNav') : collapsed.value ? t('nav.expandSidebar') : t('nav.collapseSidebar'))
const skipLinkLabel = computed(() => locale.value === 'en' ? 'Skip to main content' : '본문으로 건너뛰기')

async function handleLogout() {
  const { ElMessageBox } = await import('element-plus')
  const confirmed = await ElMessageBox.confirm(t('nav.logoutConfirm'), t('nav.logoutTitle'), {
    confirmButtonText: t('nav.logoutAction'),
    cancelButtonText: t('common.cancel'),
    type: 'warning'
  })
    .then(() => true)
    .catch(() => false)
  if (!confirmed) return
  auth.logout()
  router.push('/login')
}

function syncIsMobile() {
  isMobile.value = mobileQuery.matches
  if (!isMobile.value) drawerOpen.value = false
}

function handleNavToggle() {
  if (isMobile.value) {
    focusPageAfterDrawer = false
    drawerOpen.value = true
    return
  }
  collapsed.value = !collapsed.value
  localStorage.setItem('sidebar_collapsed', collapsed.value ? '1' : '0')
}

function restoreDrawerFocus() {
  const target = focusPageAfterDrawer ? mainContent.value : navToggle.value
  focusPageAfterDrawer = false
  target?.focus({ preventScroll: true })
}

function closeCurrentDrawerLink(event: MouseEvent, target: string) {
  if (route.path === target && event.button === 0 && !event.metaKey && !event.ctrlKey && !event.shiftKey && !event.altKey) {
    drawerOpen.value = false
  }
}

function focusMain() {
  mainContent.value?.focus({ preventScroll: true })
}

function onKeydown(e: KeyboardEvent) {
  if (e.ctrlKey && e.shiftKey && String(e.key || '').toLowerCase() === 'd') {
    e.preventDefault()
    debugOpen.value = !debugOpen.value
    localStorage.setItem('debug_panel_open', debugOpen.value ? '1' : '0')
  }
}

onMounted(() => {
  syncIsMobile()
  mobileQuery.addEventListener('change', syncIsMobile)

  const saved = localStorage.getItem('debug_panel_open')
  debugOpen.value = saved === '1'

  window.addEventListener('keydown', onKeydown)
  void phone.initialize()
})

onUnmounted(() => {
  mobileQuery.removeEventListener('change', syncIsMobile)
  window.removeEventListener('keydown', onKeydown)
  phone.dispose()
})

watch(
  () => route.path,
  async () => {
    if (drawerOpen.value) {
      focusPageAfterDrawer = true
      drawerOpen.value = false
    }
    await nextTick()
    if (mainContent.value) mainContent.value.scrollTop = 0
  }
)

watch(
  () => debugOpen.value,
  (v) => {
    localStorage.setItem('debug_panel_open', v ? '1' : '0')
  }
)

watch(
  () => debugCollector.openPanelRequestAt.value,
  (ts) => {
    if (!ts) return
    debugOpen.value = true
  }
)

</script>

<template>
  <div v-if="auth.isAuthenticated && route.name !== 'Login'" class="flow-shell" :class="{ 'is-collapsed': collapsed }">
    <a class="skip-link" href="#hideck-main" @click.prevent="focusMain">{{ skipLinkLabel }}</a>

    <aside v-if="!isMobile" class="app-sidebar">
      <div class="sidebar-brand" aria-label="HiDeck">
        <span class="sidebar-brand-icon" aria-hidden="true">H</span>
        <span class="sidebar-brand-title">HiDeck</span>
      </div>
      <nav id="hideck-side-nav" class="sidebar-nav" aria-label="HiDeck">
        <RouterLink
          v-for="item in menuItems"
          :key="item.index"
          :to="item.index"
          class="nav-link"
          :aria-label="item.label"
          :title="collapsed ? item.label : undefined"
        >
          <component :is="item.icon" aria-hidden="true" />
          <span class="nav-label">{{ item.label }}</span>
        </RouterLink>
      </nav>
      <footer class="sidebar-tools">
        <span class="sidebar-account" :title="t('nav.administrator')">{{ t('nav.admin') }}</span>
        <button type="button" class="icon-control locale-control" :aria-label="localeHint" :title="localeHint" @click="toggleLocale">{{ localeMark }}</button>
        <button type="button" class="icon-control" :aria-label="t('nav.logout')" :title="t('nav.logout')" @click="handleLogout">
          <SignOut24Regular aria-hidden="true" />
        </button>
      </footer>
    </aside>

    <el-drawer
      v-model="drawerOpen"
      :title="t('nav.mobileNav')"
      direction="ltr"
      size="min(280px, calc(100vw - 32px))"
      class="mobile-drawer"
      append-to-body
      @closed="restoreDrawerFocus"
    >
      <nav class="sidebar-nav" aria-label="HiDeck">
        <RouterLink
          v-for="item in menuItems"
          :key="item.index"
          :to="item.index"
          class="nav-link"
          @click="closeCurrentDrawerLink($event, item.index)"
        >
          <component :is="item.icon" aria-hidden="true" />
          <span>{{ item.label }}</span>
        </RouterLink>
      </nav>
      <footer class="sidebar-tools">
        <span class="sidebar-account" :title="t('nav.administrator')">{{ t('nav.admin') }}</span>
        <button type="button" class="icon-control locale-control" :aria-label="localeHint" :title="localeHint" @click="toggleLocale">{{ localeMark }}</button>
        <button type="button" class="icon-control" :aria-label="t('nav.logout')" :title="t('nav.logout')" @click="handleLogout">
          <SignOut24Regular aria-hidden="true" />
        </button>
      </footer>
    </el-drawer>

    <div class="app-content">
      <header class="app-topbar">
        <div class="topbar-location">
          <button
            ref="navToggle"
            type="button"
            class="icon-control"
            :aria-label="navToggleLabel"
            :title="navToggleLabel"
            :aria-expanded="isMobile ? drawerOpen : !collapsed"
            :aria-controls="isMobile ? undefined : 'hideck-side-nav'"
            :aria-haspopup="isMobile ? 'dialog' : undefined"
            @click="handleNavToggle"
          >
            <Expand v-if="isMobile || collapsed" aria-hidden="true" />
            <Fold v-else aria-hidden="true" />
          </button>
          <span>{{ activeMenuItem?.label ?? 'HiDeck' }}</span>
        </div>
        <div class="topbar-tools">
          <span class="service-state">{{ t('nav.live') }}</span>
          <SmsNotificationCenter />
          <SwitchDark />
        </div>
      </header>

      <PhoneCallBar />

      <main id="hideck-main" ref="mainContent" class="app-main" tabindex="-1">
        <div class="main-inner">
          <router-view v-slot="{ Component, route: r }">
            <ErrorBoundary v-if="Component" :key="r.path" :title="t('appUi.renderFailed')">
              <component :is="Component" />
            </ErrorBoundary>
            <LoadingScreen v-else :title="t('common.loadingPage')" :subtitle="t('common.loadingPageHint')" />
          </router-view>
        </div>
      </main>

      <nav v-if="isMobile" class="mobile-bottom-nav" :aria-label="t('nav.mobileNav')">
        <RouterLink
          v-for="item in mobileMenuItems"
          :key="item.index"
          :to="item.index"
          class="nav-link"
          :aria-label="item.label"
          :title="item.label"
        >
          <component :is="item.icon" aria-hidden="true" />
        </RouterLink>
      </nav>
    </div>
    <DebugPanel v-model="debugOpen" />
  </div>
</template>

<style scoped>
.flow-shell {
  display: grid;
  grid-template-columns: 184px minmax(0, 1fr);
  height: 100%;
  height: 100dvh;
  max-height: 100%;
  min-height: 0;
}

.flow-shell.is-collapsed {
  grid-template-columns: 60px minmax(0, 1fr);
}

.skip-link {
  position: fixed;
  z-index: 100;
  inset: 8px auto auto 8px;
  padding: 8px 12px;
  border: 1px solid var(--ui-border);
  border-radius: var(--ui-radius-sm);
  background: var(--ui-surface);
  color: var(--ui-text);
}

.skip-link:not(:focus) { clip-path: inset(50%); }

.app-sidebar {
  display: flex;
  flex-direction: column;
  min-height: 0;
  overflow-y: auto;
  border-inline-end: 1px solid var(--ui-border);
  background: var(--ui-nav-surface);
  color: var(--ui-nav-text);
}

.sidebar-brand {
  display: flex;
  flex: 0 0 auto;
  min-height: 52px;
  align-items: center;
  gap: 9px;
  padding-inline: 14px;
  border-bottom: 1px solid var(--ui-border);
  font-weight: 750;
}

.sidebar-brand-icon {
  display: grid;
  width: 24px;
  height: 24px;
  flex: 0 0 24px;
  place-items: center;
  border-radius: 4px;
  background: var(--ui-primary-solid);
  color: var(--ui-on-primary);
  font-size: var(--ui-font-caption);
}

.sidebar-nav {
  display: grid;
  gap: 3px;
  padding: 10px 8px;
}

.nav-link, .icon-control {
  display: inline-flex;
  min-width: 0;
  align-items: center;
  gap: 9px;
  border-radius: var(--ui-radius-sm);
  color: var(--ui-nav-text);
}

.nav-link {
  min-height: 38px;
  padding-inline: 10px;
  border-inline-start: 3px solid transparent;
  font-size: var(--ui-font-body-sm);
  font-weight: 550;
  text-decoration: none;
}

.nav-link svg, .icon-control svg { width: 18px; height: 18px; flex: 0 0 18px; }
.nav-link:hover, .icon-control:hover { background: var(--ui-surface-muted); }

.nav-link[aria-current="page"] {
  border-inline-start-color: var(--ui-accent);
  background: var(--ui-selected);
  color: var(--ui-nav-active);
  font-weight: 700;
}

.icon-control {
  width: 36px;
  height: 36px;
  flex: 0 0 auto;
  justify-content: center;
  cursor: pointer;
}

.sidebar-tools {
  display: flex;
  align-items: center;
  gap: 2px;
  margin-top: auto;
  padding: 8px;
  border-top: 1px solid var(--ui-border);
}

.sidebar-account {
  min-width: 0;
  flex: 1;
  padding-inline-start: 6px;
  overflow: hidden;
  color: var(--ui-nav-muted);
  font-size: var(--ui-font-caption);
  white-space: nowrap;
  text-overflow: ellipsis;
}

.locale-control { font-size: var(--ui-font-caption); font-weight: 700; }
.is-collapsed .app-sidebar :is(.sidebar-brand, .nav-link) { justify-content: center; padding-inline: 0; }
.is-collapsed .app-sidebar .nav-link { border-inline-end: 3px solid transparent; }
.is-collapsed .app-sidebar :is(.sidebar-brand-title, .nav-label, .sidebar-account) { display: none; }
.is-collapsed .app-sidebar .sidebar-tools { flex-direction: column; }

.app-content {
  display: flex;
  min-width: 0;
  min-height: 0;
  flex-direction: column;
}

.app-topbar {
  z-index: 10;
  display: flex;
  flex: 0 0 auto;
  min-height: 52px;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding-inline: var(--ui-shell-gutter);
  border-bottom: 1px solid var(--ui-border);
  background: var(--ui-bg);
}

.topbar-location, .topbar-tools { display: flex; align-items: center; gap: 8px; }
.topbar-location { min-width: 0; font-size: var(--ui-font-body-sm); font-weight: 650; }
.topbar-location span { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.topbar-tools { flex: 0 0 auto; }

.service-state {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  color: var(--ui-success);
  font-size: var(--ui-font-caption);
  font-weight: 650;
}

.service-state::before {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: currentColor;
  content: '';
}

.app-main {
  min-width: 0;
  min-height: 0;
  flex: 1;
  overflow: auto;
  padding: var(--ui-shell-gutter);
}

.app-main:focus-visible { outline-offset: -2px; }
.main-inner { max-width: 1680px; min-width: 0; margin-inline: auto; }

:global(.el-drawer.mobile-drawer) {
  border: 0;
  border-inline-end: 1px solid var(--ui-border);
  border-radius: 0;
  background: var(--ui-nav-surface);
  box-shadow: none;
}

:global(.mobile-drawer .el-drawer__header) {
  margin: 0;
  padding: 10px 14px;
  border-bottom: 1px solid var(--ui-border);
  color: var(--ui-text);
  font-weight: 700;
}

:global(.mobile-drawer .el-drawer__body) {
  display: flex;
  flex-direction: column;
  padding: 0;
}

.mobile-bottom-nav {
  display: grid;
  flex: 0 0 auto;
  grid-template-columns: repeat(5, minmax(0, 1fr));
  gap: 4px;
  padding: 4px 8px calc(4px + env(safe-area-inset-bottom));
  border-top: 1px solid var(--ui-border);
  background: var(--ui-bg);
}

.mobile-bottom-nav .nav-link {
  justify-content: center;
  padding-inline: 0;
  border-inline: 0;
  border-bottom: 3px solid transparent;
  border-top: 3px solid transparent;
}

.mobile-bottom-nav .nav-link[aria-current="page"] { border-bottom-color: var(--ui-accent); }

@media (max-width: 820px) {
  .flow-shell, .flow-shell.is-collapsed { grid-template-columns: minmax(0, 1fr); }
  .nav-link, .icon-control { min-height: 44px; }
  .icon-control { width: 44px; }
}

@media (max-width: 480px) {
  .service-state { display: none; }
}
</style>
