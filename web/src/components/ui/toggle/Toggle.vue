<script lang="ts">
// Time of the last touch on any toggle. It is shared: when iOS delivers a synthesized click to a toggle
// that was never touched, that toggle must still recognize the click as synthetic.
let lastTouchAt = Number.NEGATIVE_INFINITY

// A click that arrives within this window after a touch is treated as synthesized by that touch.
const synthesizedClickWindow = 1000
</script>

<script setup lang="ts">
import type { PrimitiveProps } from 'reka-ui'
import type { HTMLAttributes } from 'vue'
import type { ToggleVariants } from '.'
import { computed, ref } from 'vue'
import { cn } from 'cn'
import { Primitive } from 'reka-ui'
import { toggleVariants } from '.'

// iOS Safari sends the click of a fast second tap to the element tapped first. For touch the toggle
// therefore flips on pointerdown and swallows the click that follows (by comparing with the last touch
// time). Mouse and keyboard keep using the click.
const props = withDefaults(defineProps<PrimitiveProps & {
  class?: HTMLAttributes['class']
  variant?: ToggleVariants['variant']
  size?: ToggleVariants['size']
  defaultValue?: boolean
  disabled?: boolean
}>(), {
  as: 'button',
  variant: 'default',
  size: 'default'
})

const model = defineModel<boolean | undefined>({ default: undefined })
const uncontrolled = ref(props.defaultValue ?? false)
const pressed = computed(() => model.value ?? uncontrolled.value)
// The value before a touch flipped it; a cancelled touch (the finger started scrolling) restores it.
const pressedBeforeTouch = ref<boolean | null>(null)
const isNativeButton = computed(() => props.as === 'button' && !props.asChild)

function setPressed(next: boolean) {
  uncontrolled.value = next
  model.value = next
}

function onPointerdown(event: PointerEvent) {
  if (event.defaultPrevented || event.pointerType === 'mouse' || !event.isPrimary || props.disabled) return
  event.preventDefault()
  ;(event.currentTarget as HTMLElement | null)?.focus()
  lastTouchAt = event.timeStamp
  pressedBeforeTouch.value = pressed.value
  setPressed(!pressed.value)
}

function onPointerup(event: PointerEvent) {
  if (pressedBeforeTouch.value === null) return
  pressedBeforeTouch.value = null
  // Measure again from the release so the click after a long press is swallowed as well.
  lastTouchAt = event.timeStamp
}

function onPointercancel() {
  if (pressedBeforeTouch.value === null) return
  setPressed(pressedBeforeTouch.value)
  pressedBeforeTouch.value = null
}

function onClick(event: MouseEvent) {
  if (props.disabled) return
  // A keyboard click has detail 0 and always toggles, even right after a touch.
  if (event.detail !== 0 && event.timeStamp - lastTouchAt < synthesizedClickWindow) {
    event.preventDefault()
    return
  }
  setPressed(!pressed.value)
}
</script>

<template>
  <Primitive
    data-slot="toggle"
    :as="as"
    :as-child="asChild"
    :type="isNativeButton ? 'button' : undefined"
    :disabled="isNativeButton ? disabled : undefined"
    :aria-disabled="!isNativeButton && disabled ? true : undefined"
    :aria-pressed="pressed"
    :data-state="pressed ? 'on' : 'off'"
    :data-disabled="disabled ? '' : undefined"
    :class="cn(toggleVariants({ variant, size }), props.class)"
    @pointerdown="onPointerdown"
    @pointerup="onPointerup"
    @pointercancel="onPointercancel"
    @click="onClick"
  >
    <slot :pressed="pressed" :model-value="pressed" :state="pressed ? 'on' : 'off'" />
  </Primitive>
</template>
