<script setup lang="ts">
import LoadingScreen from '../components/LoadingScreen.vue'
import SwitchDark from '../components/SwitchDark.vue'
import SwitchLocale from '../components/SwitchLocale.vue'
</script>

<template>
  <div class="unauthenticated-shell">
    <header class="session-tools">
      <SwitchLocale />
      <SwitchDark />
    </header>
    <div class="session-content">
      <router-view v-slot="{ Component }">
        <Suspense>
          <template #default>
            <component :is="Component" />
          </template>
          <template #fallback>
            <LoadingScreen />
          </template>
        </Suspense>
      </router-view>
    </div>
  </div>
</template>

<style scoped>
.unauthenticated-shell {
  display: flex;
  flex-direction: column;
  height: 100%;
  height: 100dvh;
  overflow: auto;
  background: var(--ui-bg);
}

.session-tools {
  display: flex;
  flex: 0 0 auto;
  min-height: 52px;
  align-items: center;
  justify-content: flex-end;
  gap: 8px;
  padding-inline: var(--ui-shell-gutter);
  border-bottom: 1px solid var(--ui-border);
}

.session-content {
  display: flex;
  flex: 1 0 auto;
  justify-content: center;
  align-items: center;
  padding: clamp(24px, 7vh, 72px) var(--ui-shell-gutter);
}
</style>
