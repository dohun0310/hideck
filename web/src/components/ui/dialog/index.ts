// Dialog on reka-ui with the d3h1 look.
//
// Element Plus mapping:
// - <el-dialog v-model="open" :title> becomes <Dialog v-model:open="open"> + <DialogContent> with
//   <DialogHeader><DialogTitle>. Width goes through a class on DialogContent, for example
//   class="sm:max-w-[560px]"; long bodies add "max-h-[calc(100dvh-2rem)] overflow-y-auto".
// - show-close=false -> :show-close-button="false"; close-on-click-modal=false ->
//   :close-on-click-outside="false"; close-on-press-escape=false -> :close-on-escape="false".
// - @open/@close -> @update:open on Dialog; @opened -> @opened on DialogContent (after the open
//   animation); @closed -> @closed on DialogContent (after the close animation).
// - Content always unmounts when closed (like destroy-on-close), so keep state that must survive
//   a close outside the dialog body.
export { default as Dialog } from './Dialog.vue'
export { default as DialogClose } from './DialogClose.vue'
export { default as DialogContent } from './DialogContent.vue'
export { default as DialogDescription } from './DialogDescription.vue'
export { default as DialogFooter } from './DialogFooter.vue'
export { default as DialogHeader } from './DialogHeader.vue'
export { default as DialogOverlay } from './DialogOverlay.vue'
export { default as DialogPortal } from './DialogPortal.vue'
export { default as DialogTitle } from './DialogTitle.vue'
export { default as DialogTrigger } from './DialogTrigger.vue'
export { useOverlayLifecycle } from './useOverlayLifecycle'
export type { OverlayDismissOptions } from './useOverlayLifecycle'
