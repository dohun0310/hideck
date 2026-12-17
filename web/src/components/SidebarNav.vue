<script setup lang="ts">
import { RouterLink } from 'vue-router'

export interface SidebarNavItem {
  index: string
  label: string
}

export interface SidebarNavGroup {
  key: string
  title: string
  items: readonly SidebarNavItem[]
}

defineProps<{
  groups: readonly SidebarNavGroup[]
  idPrefix: string
  navId?: string
}>()

const emit = defineEmits<{
  navigate: [event: MouseEvent, index: string]
}>()
</script>

<template>
  <nav :id="navId" class="sidebar-nav" aria-label="HiDeck">
    <section
      v-for="group in groups"
      :key="group.key"
      class="nav-group"
      :aria-labelledby="`${idPrefix}-${group.key}`"
    >
      <h2 :id="`${idPrefix}-${group.key}`" class="nav-group-title">{{ group.title }}</h2>
      <RouterLink
        v-for="item in group.items"
        :key="item.index"
        :to="item.index"
        class="nav-link"
        @click="emit('navigate', $event, item.index)"
      >{{ item.label }}</RouterLink>
    </section>
  </nav>
</template>

<style scoped>
.sidebar-nav {
  display: grid;
  gap: 18px;
  padding: 14px 10px;
}

.nav-group {
  display: grid;
  gap: 1px;
}

.nav-group-title {
  margin: 0 0 4px;
  padding-inline: 10px;
  color: var(--ui-nav-muted);
  font-size: var(--ui-font-caption);
  font-weight: 600;
  letter-spacing: 0;
}

.nav-link {
  display: flex;
  min-height: 34px;
  align-items: center;
  padding-inline: 10px;
  border-radius: var(--ui-radius-sm);
  color: var(--ui-nav-text);
  font-size: var(--ui-font-body-sm);
  font-weight: 500;
  text-decoration: none;
}

.nav-link:hover {
  background: var(--ui-surface-muted);
  color: var(--ui-text);
}

.nav-link[aria-current="page"] {
  background: var(--ui-selected);
  color: var(--ui-nav-active);
  font-weight: 650;
}

@media (max-width: 820px) {
  .nav-link { min-height: 44px; }
}
</style>
