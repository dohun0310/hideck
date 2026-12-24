<script setup lang="ts">
import type { HTMLAttributes } from 'vue'
import { EyeIcon, EyeOffIcon } from '@lucide/vue'
import { computed, ref, useAttrs } from 'vue'
import { t } from '../../../i18n'
import InputGroup from './InputGroup.vue'
import InputGroupAddon from './InputGroupAddon.vue'
import InputGroupButton from './InputGroupButton.vue'
import InputGroupInput from './InputGroupInput.vue'

// Attributes (placeholder, autocomplete, name, aria-invalid, listeners) go to the input; class goes to the group.
defineOptions({ inheritAttrs: false })

const props = defineProps<{
  class?: HTMLAttributes['class']
  inputClass?: HTMLAttributes['class']
  disabled?: boolean
  clearable?: boolean
}>()

const emit = defineEmits<{
  clear: []
}>()

const model = defineModel<string | null>()
const attrs = useAttrs()
const visible = ref(false)
const inputRef = ref<InstanceType<typeof InputGroupInput>>()

defineExpose({
  focus: (options?: FocusOptions) => inputRef.value?.focus(options),
  blur: () => inputRef.value?.blur(),
  select: () => inputRef.value?.select(),
  input: computed(() => inputRef.value?.input),
  visible
})
</script>

<template>
  <InputGroup :class="props.class" :disabled="disabled">
    <InputGroupInput
      ref="inputRef"
      v-model="model"
      v-bind="attrs"
      :type="visible ? 'text' : 'password'"
      :disabled="disabled"
      :clearable="clearable"
      :class="inputClass"
      @clear="emit('clear')"
    />
    <InputGroupAddon v-if="$slots.prefix">
      <slot name="prefix" />
    </InputGroupAddon>
    <InputGroupAddon align="inline-end">
      <InputGroupButton
        size="icon-xs"
        :disabled="disabled"
        :aria-label="visible ? t('ui.hidePassword') : t('ui.showPassword')"
        :aria-pressed="visible"
        @click="visible = !visible"
      >
        <EyeOffIcon v-if="visible" />
        <EyeIcon v-else />
      </InputGroupButton>
    </InputGroupAddon>
  </InputGroup>
</template>
