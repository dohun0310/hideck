<script setup lang="ts">
import { computed } from 'vue'
import { MoonIcon, SunIcon, SunMoonIcon } from '@lucide/vue'
import { t } from '../i18n'
import { useTheme } from '../composables/useTheme'

const { preference, cycleTheme } = useTheme()

const label = computed(() => t(`theme.${preference.value}`))
</script>

<template>
  <el-tooltip :content="label" placement="bottom">
    <el-button circle class="theme-toggle" :aria-label="label" @click="cycleTheme">
      <el-icon v-if="preference === 'dark'"><MoonIcon /></el-icon>
      <el-icon v-else-if="preference === 'light'"><SunIcon /></el-icon>
      <el-icon v-else><SunMoonIcon /></el-icon>
    </el-button>
  </el-tooltip>
</template>

<style scoped>
.theme-toggle {
  width: 38px;
  height: 38px;
  border-color: var(--ui-border);
  background: var(--ui-surface);
  color: var(--ui-text-muted);
}

.theme-toggle:hover {
  border-color: var(--ui-text);
  color: var(--ui-text);
}
</style>
