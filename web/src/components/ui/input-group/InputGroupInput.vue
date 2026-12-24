<script setup lang="ts">
import type { HTMLAttributes } from 'vue'
import { XIcon } from '@lucide/vue'
import { computed, ref, useAttrs } from 'vue'
import { cn } from 'cn'
import { t } from '../../../i18n'
import InputGroupAddon from './InputGroupAddon.vue'
import InputGroupButton from './InputGroupButton.vue'
import { Input } from '../input'

defineOptions({ inheritAttrs: false })

const props = defineProps<{
  class?: HTMLAttributes['class']
  // Renders a clear button as an inline-end addon while the value is not empty.
  clearable?: boolean
}>()

const emit = defineEmits<{
  clear: []
}>()

const model = defineModel<string | number | null>()
const attrs = useAttrs()
const inputRef = ref<InstanceType<typeof Input>>()

const isLocked = computed(() => {
  const isOn = (value: unknown) => value === '' || value === true || value === 'true'
  return isOn(attrs.disabled) || isOn(attrs.readonly)
})
const showClear = computed(() => props.clearable && !isLocked.value && model.value != null && model.value !== '')

function clear() {
  model.value = ''
  emit('clear')
  inputRef.value?.focus()
}

defineExpose({
  focus: (options?: FocusOptions) => inputRef.value?.focus(options),
  blur: () => inputRef.value?.blur(),
  select: () => inputRef.value?.select(),
  input: computed(() => inputRef.value?.input)
})
</script>

<template>
  <Input
    ref="inputRef"
    v-model="model"
    v-bind="attrs"
    data-slot="input-group-control"
    :class="cn(
      'flex-1 rounded-none border-0 bg-transparent shadow-none focus-visible:ring-0 dark:bg-transparent',
      props.class
    )"
  />
  <InputGroupAddon v-if="showClear" align="inline-end">
    <InputGroupButton size="icon-xs" :aria-label="t('ui.clear')" @click="clear">
      <XIcon />
    </InputGroupButton>
  </InputGroupAddon>
</template>
