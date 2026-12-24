<script setup lang="ts">
import type { HTMLAttributes } from 'vue'
import { XIcon } from '@lucide/vue'
import { cn } from 'cn'
import { t } from '../../../i18n'
import { Button } from '../button'

const props = withDefaults(defineProps<{
  class?: HTMLAttributes['class']
  showRemove?: boolean
  disabled?: boolean
  // Accessible name of the remove button, e.g. "Remove modem 1". Defaults to ui.clear.
  removeLabel?: string
}>(), { showRemove: true })

const emits = defineEmits<{ remove: [] }>()
</script>

<template>
  <span
    data-slot="combobox-chip"
    :data-disabled="disabled ? '' : undefined"
    :class="cn(
      'flex h-[calc(--spacing(5.5))] w-fit items-center justify-center gap-1 rounded-sm bg-muted px-1.5 text-xs font-medium whitespace-nowrap text-foreground has-disabled:pointer-events-none has-disabled:cursor-not-allowed has-disabled:opacity-50 has-data-[slot=combobox-chip-remove]:pr-0',
      props.class
    )"
  >
    <slot />
    <Button
      v-if="showRemove"
      data-slot="combobox-chip-remove"
      variant="ghost"
      size="icon-xs"
      tabindex="-1"
      :disabled="disabled"
      :aria-label="removeLabel ?? t('ui.clear')"
      class="-ml-1 opacity-50 hover:opacity-100"
      @pointerdown.prevent
      @click.stop="emits('remove')"
    >
      <XIcon class="pointer-events-none" />
    </Button>
  </span>
</template>
