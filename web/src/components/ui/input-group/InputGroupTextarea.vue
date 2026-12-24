<script setup lang="ts">
import type { HTMLAttributes } from 'vue'
import { computed, ref } from 'vue'
import { cn } from 'cn'
import { Textarea } from '../textarea'

const props = defineProps<{
  class?: HTMLAttributes['class']
}>()

const model = defineModel<string | null>()
const textareaRef = ref<InstanceType<typeof Textarea>>()

defineExpose({
  focus: (options?: FocusOptions) => textareaRef.value?.focus(options),
  blur: () => textareaRef.value?.blur(),
  select: () => textareaRef.value?.select(),
  textarea: computed(() => textareaRef.value?.textarea)
})
</script>

<template>
  <Textarea
    ref="textareaRef"
    v-model="model"
    data-slot="input-group-control"
    :class="cn(
      'flex-1 resize-none rounded-none border-0 bg-transparent py-3 shadow-none focus-visible:ring-0 dark:bg-transparent',
      props.class
    )"
  />
</template>
