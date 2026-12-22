<script setup lang="ts">
import { computed, defineAsyncComponent, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import { RouterLink, useRouter, useRoute } from 'vue-router'
import { useAuthStore } from '../stores/auth'
import { usePhoneStore } from '../stores/phone'
import { LayoutDashboardIcon, MenuIcon, MessageSquareIcon, PhoneIcon, SmartphoneIcon, TerminalIcon } from '@lucide/vue'
import LoadingScreen from '../components/LoadingScreen.vue'
import ErrorBoundary from '../components/ErrorBoundary.vue'
import SwitchDark from '../components/SwitchDark.vue'
import SidebarNav from '../components/SidebarNav.vue'
import { MessageBox } from '../components/ui/message-box'
import { Sheet, SheetContent, SheetHeader, SheetTitle } from '../components/ui/sheet'
import { t, useLocale } from '../i18n'
import PhoneCallBar from '../components/PhoneCallBar.vue'
import SmsNotificationCenter from '../components/sms/SmsNotificationCenter.vue'
import { debugCollector } from '../debug/collector'


const router = useRouter()
const route = useRoute()
const auth = useAuthStore()
const phone = usePhoneStore()
const mobileQuery = window.matchMedia('(max-width: 820px)')
const isMobile = ref(mobileQuery.matches)
const mainContent = ref<HTMLElement | null>(null)
const navToggle = ref<HTMLButtonElement | null>(null)
let focusPageAfterDrawer = false
const drawerOpen = ref(false)
const debugOpen = ref(false)
const DebugPanel = defineAsyncComponent(() => import('../components/DebugPanel.vue'))

const { locale } = useLocale()
const navGroups = computed(() => [
  { key: 'overview', title: t('nav.groupOverview'), items: [
    { index: '/', label: t('nav.dashboard') },
    { index: '/devices', label: t('nav.devices') }
  ] },
  { key: 'communication', title: t('nav.groupCommunication'), items: [
    { index: '/sms', label: t('nav.sms') },
    { index: '/phone', label: t('nav.phone') }
  ] },
  { key: 'automation', title: t('nav.groupAutomation'), items: [
    { index: '/commands', label: t('nav.commands') },
    { index: '/automatic-tasks', label: t('nav.tasks') }
  ] },
  { key: 'system', title: t('nav.groupSystem'), items: [
    { index: '/proxy', label: t('nav.proxy') },
    { index: '/logs', label: t('nav.logs') },
    { index: '/settings', label: t('nav.settings') }
  ] }
])
const menuItems = computed(() => navGroups.value.flatMap((group) => group.items))
const mobileIcons = { '/': LayoutDashboardIcon, '/devices': SmartphoneIcon, '/sms': MessageSquareIcon, '/phone': PhoneIcon, '/commands': TerminalIcon }
const mobileMenuItems = computed(() => menuItems.value
  .filter((item) => item.index in mobileIcons)
  .map((item) => ({ ...item, icon: mobileIcons[item.index as keyof typeof mobileIcons] })))
const activeMenuItem = computed(() => menuItems.value.find((item) => item.index === route.path))
const skipLinkLabel = computed(() => locale.value === 'en' ? 'Skip to main content' : '본문으로 건너뛰기')

async function handleLogout() {
  const confirmed = await MessageBox.confirm(t('nav.logoutConfirm'), t('nav.logoutTitle'), {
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

function openDrawer() {
  focusPageAfterDrawer = false
  drawerOpen.value = true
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

function resumePhone(event: Event) {
  if (document.visibilityState !== 'visible') return
  if (event.type === 'pageshow' && !(event as PageTransitionEvent).persisted) return
  void phone.syncActiveCalls()
}

onMounted(() => {
  document.addEventListener('visibilitychange', resumePhone)
  window.addEventListener('pageshow', resumePhone)
  syncIsMobile()
  mobileQuery.addEventListener('change', syncIsMobile)

  const saved = localStorage.getItem('debug_panel_open')
  debugOpen.value = saved === '1'

  window.addEventListener('keydown', onKeydown)
  void phone.initialize()
})

onUnmounted(() => {
  mobileQuery.removeEventListener('change', syncIsMobile)
  document.removeEventListener('visibilitychange', resumePhone)
  window.removeEventListener('pageshow', resumePhone)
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
  <div v-if="auth.isAuthenticated && route.name !== 'Login'" class="flow-shell">
    <a class="skip-link" href="#hideck-main" @click.prevent="focusMain">{{ skipLinkLabel }}</a>

    <aside v-if="!isMobile" class="app-sidebar">
      <div class="sidebar-brand">
        <span class="sidebar-brand-title">HiDeck</span>
      </div>
      <SidebarNav :groups="navGroups" id-prefix="side-nav" nav-id="hideck-side-nav" />
      <footer class="sidebar-footer">
        <button type="button" class="sidebar-logout" @click="handleLogout">{{ t('nav.logout') }}</button>
      </footer>
    </aside>

    <Sheet v-model:open="drawerOpen">
      <SheetContent
        side="left"
        class="mobile-drawer w-[min(280px,calc(100vw-32px))] gap-0 sm:max-w-none"
        @close-auto-focus.prevent
        @closed="restoreDrawerFocus"
      >
        <SheetHeader class="mobile-drawer-header">
          <SheetTitle>{{ t('nav.mobileNav') }}</SheetTitle>
        </SheetHeader>
        <div class="mobile-drawer-body">
          <SidebarNav :groups="navGroups" id-prefix="drawer-nav" @navigate="closeCurrentDrawerLink" />
          <footer class="sidebar-footer">
            <button type="button" class="sidebar-logout" @click="handleLogout">{{ t('nav.logout') }}</button>
          </footer>
        </div>
      </SheetContent>
    </Sheet>

    <div class="app-content">
      <header class="app-topbar">
        <div class="topbar-location">
          <button
            v-if="isMobile"
            ref="navToggle"
            type="button"
            class="icon-control"
            :aria-label="t('nav.openNav')"
            :title="t('nav.openNav')"
            :aria-expanded="drawerOpen"
            aria-haspopup="dialog"
            @click="openDrawer"
          >
            <MenuIcon aria-hidden="true" />
          </button>
          <span>{{ activeMenuItem?.label ?? 'HiDeck' }}</span>
        </div>
        <div class="topbar-tools">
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
          class="bottom-nav-link"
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
  grid-template-columns: 200px minmax(0, 1fr);
  height: 100%;
  height: 100dvh;
  max-height: 100%;
  min-height: 0;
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
  padding-inline: 20px;
  border-bottom: 1px solid var(--ui-border);
}

.sidebar-brand-title {
  color: var(--ui-text);
  font-size: var(--ui-font-body);
  font-weight: 700;
}

.sidebar-footer {
  margin-top: auto;
  padding: 10px;
  border-top: 1px solid var(--ui-border);
}

.sidebar-logout {
  width: 100%;
  min-height: 34px;
  padding-inline: 10px;
  border-radius: var(--ui-radius-sm);
  color: var(--ui-nav-muted);
  font-size: var(--ui-font-body-sm);
  text-align: start;
  cursor: pointer;
}

.sidebar-logout:hover { background: var(--ui-surface-muted); color: var(--ui-text); }

.icon-control {
  display: inline-flex;
  width: 36px;
  height: 36px;
  flex: 0 0 auto;
  align-items: center;
  justify-content: center;
  border-radius: var(--ui-radius-sm);
  color: var(--ui-nav-text);
  cursor: pointer;
}

.icon-control svg { width: 18px; height: 18px; }
.icon-control:hover { background: var(--ui-surface-muted); }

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

.app-main {
  min-width: 0;
  min-height: 0;
  flex: 1;
  overflow: auto;
  padding: var(--ui-shell-gutter);
}

.app-main:focus-visible { outline-offset: -2px; }
.main-inner { max-width: 1680px; min-width: 0; margin-inline: auto; }

:global(.mobile-drawer) {
  border: 0;
  border-inline-end: 1px solid var(--ui-border);
  border-radius: 0;
  background: var(--ui-nav-surface);
  box-shadow: none;
}

:global(.mobile-drawer .mobile-drawer-header) {
  margin: 0;
  padding: 10px 20px;
  border-bottom: 1px solid var(--ui-border);
  color: var(--ui-text);
  font-weight: 700;
}

:global(.mobile-drawer .mobile-drawer-body) {
  display: flex;
  flex: 1;
  min-height: 0;
  flex-direction: column;
  overflow-y: auto;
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

.bottom-nav-link {
  display: flex;
  min-height: 44px;
  align-items: center;
  justify-content: center;
  border-radius: var(--ui-radius-sm);
  color: var(--ui-nav-muted);
}

.bottom-nav-link svg { width: 20px; height: 20px; }
.bottom-nav-link[aria-current="page"] { color: var(--ui-nav-active); }

@media (max-width: 820px) {
  .flow-shell { grid-template-columns: minmax(0, 1fr); }
  .sidebar-logout { min-height: 44px; }
  .icon-control { width: 44px; height: 44px; }
}
</style>
