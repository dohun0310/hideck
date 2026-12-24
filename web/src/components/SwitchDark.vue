<script setup lang="ts">
import { computed } from 'vue'
import { MoonIcon, SunIcon, SunMoonIcon } from '@lucide/vue'
import { t } from '../i18n'
import { useTheme } from '../composables/useTheme'
import { Button } from './ui/button'
import { Tooltip, TooltipContent, TooltipTrigger } from './ui/tooltip'

const { preference, cycleTheme } = useTheme()

const label = computed(() => t(`theme.${preference.value}`))
</script>

<template>
  <Tooltip>
    <TooltipTrigger as-child>
      <Button variant="outline" size="icon" class="theme-toggle rounded-full" :aria-label="label" @click="cycleTheme">
        <MoonIcon v-if="preference === 'dark'" class="size-4" aria-hidden="true" />
        <SunIcon v-else-if="preference === 'light'" class="size-4" aria-hidden="true" />
        <SunMoonIcon v-else class="size-4" aria-hidden="true" />
      </Button>
    </TooltipTrigger>
    <TooltipContent side="bottom">{{ label }}</TooltipContent>
  </Tooltip>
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
