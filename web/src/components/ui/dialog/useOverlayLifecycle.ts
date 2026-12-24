import { nextTick, onBeforeUnmount, watch } from 'vue'
import { injectDialogRootContext } from 'reka-ui'

export interface OverlayDismissOptions {
  closeOnClickOutside: boolean
  closeOnEscape: boolean
}

type DismissEvent = { preventDefault: () => void }

function hasRunningAnimation(element: Element | null | undefined): boolean {
  if (!element) return false
  const style = getComputedStyle(element)
  return style.animationName !== 'none' && parseFloat(style.animationDuration) > 0
}

/**
 * Guards outside-click and Escape dismissal and reports when the open animation
 * finished (`opened`) and when the close animation finished (`closed`), matching
 * el-dialog/el-drawer @opened and @closed. Must run inside a reka-ui DialogRoot.
 */
export function useOverlayLifecycle(
  options: () => OverlayDismissOptions,
  emitOpened: () => void,
  emitClosed: () => void
) {
  const rootContext = injectDialogRootContext()
  let pending: 'open' | 'closed' | null = null
  let frame = 0

  function settle(state: 'open' | 'closed') {
    if (pending !== state) return
    pending = null
    if (state === 'open') emitOpened()
    else emitClosed()
  }

  watch(rootContext.open, (open) => {
    const state = open ? 'open' : 'closed'
    pending = state
    cancelAnimationFrame(frame)
    void nextTick(() => {
      frame = requestAnimationFrame(() => {
        const element = rootContext.contentElement?.value as Element | undefined
        // Without an animation (reduced motion or a class override) no animationend arrives.
        if (!hasRunningAnimation(element)) settle(state)
      })
    })
  })

  onBeforeUnmount(() => cancelAnimationFrame(frame))

  function onAnimationEnd(event: AnimationEvent) {
    if (event.target !== event.currentTarget) return
    const state = (event.currentTarget as HTMLElement).dataset.state
    if (state === 'open' || state === 'closed') settle(state)
  }

  function onPointerDownOutside(event: DismissEvent) {
    if (!options().closeOnClickOutside) event.preventDefault()
  }
  function onInteractOutside(event: DismissEvent) {
    if (!options().closeOnClickOutside) event.preventDefault()
  }
  function onEscapeKeyDown(event: DismissEvent) {
    if (!options().closeOnEscape) event.preventDefault()
  }

  return { onPointerDownOutside, onInteractOutside, onEscapeKeyDown, onAnimationEnd }
}
