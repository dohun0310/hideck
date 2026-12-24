<script setup lang="ts">
import type { HTMLAttributes } from 'vue'
import { ref } from 'vue'
import { cn } from 'cn'

const props = defineProps<{
  class?: HTMLAttributes['class']
}>()

const model = defineModel<string | null>()
const textareaRef = ref<HTMLTextAreaElement>()

defineExpose({
  focus: (options?: FocusOptions) => textareaRef.value?.focus(options),
  blur: () => textareaRef.value?.blur(),
  select: () => textareaRef.value?.select(),
  textarea: textareaRef
})
</script>

<template>
  <textarea
    ref="textareaRef"
    v-model="model"
    data-slot="textarea"
    :class="cn(
      'flex field-sizing-content min-h-16 w-full rounded-md border border-input bg-transparent px-3 py-2 text-base transition-[color,box-shadow] outline-none placeholder:text-muted-foreground focus-visible:border-ring focus-visible:ring-[3px] focus-visible:ring-ring/50 disabled:cursor-not-allowed disabled:opacity-50 aria-invalid:border-destructive aria-invalid:ring-destructive/20 md:text-sm dark:aria-invalid:ring-destructive/40',
      props.class
    )"
  />
</template>
