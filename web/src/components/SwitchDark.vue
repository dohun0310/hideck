<script setup lang="ts">
import { computed } from 'vue'
import { DarkTheme24Regular, WeatherMoon24Regular, WeatherSunny24Regular } from '@vicons/fluent'
import { t } from '../i18n'
import { useTheme } from '../composables/useTheme'

const { preference, cycleTheme } = useTheme()

const label = computed(() => t(`theme.${preference.value}`))
</script>

<template>
  <el-tooltip :content="label" placement="bottom">
    <el-button circle class="theme-toggle" :aria-label="label" @click="cycleTheme">
      <el-icon v-if="preference === 'dark'"><WeatherMoon24Regular /></el-icon>
      <el-icon v-else-if="preference === 'light'"><WeatherSunny24Regular /></el-icon>
      <el-icon v-else><DarkTheme24Regular /></el-icon>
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
