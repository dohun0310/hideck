// Sheet (side panel) on reka-ui Dialog with the d3h1 look. Replaces el-drawer.
//
// Element Plus mapping:
// - <el-drawer v-model direction="rtl|ltr|ttb|btt"> -> <Sheet v-model:open> + <SheetContent
//   side="right|left|top|bottom">. size="480px" -> class="w-[480px] sm:max-w-none" (left/right) or
//   class="h-[60vh]" (top/bottom). size="100%" -> class="w-full sm:max-w-none".
// - :modal="false" -> <Sheet :modal="false"> (no overlay, page stays interactive).
// - show-close, close-on-click-modal, close-on-press-escape, @opened and @closed work as on
//   DialogContent (:show-close-button, :close-on-click-outside, :close-on-escape, @opened, @closed).
// - The body does not scroll by itself: put "overflow-y-auto" on the scrolling region.
export { default as Sheet } from './Sheet.vue'
export { default as SheetClose } from './SheetClose.vue'
export { default as SheetContent } from './SheetContent.vue'
export { default as SheetDescription } from './SheetDescription.vue'
export { default as SheetFooter } from './SheetFooter.vue'
export { default as SheetHeader } from './SheetHeader.vue'
export { default as SheetOverlay } from './SheetOverlay.vue'
export { default as SheetTitle } from './SheetTitle.vue'
export { default as SheetTrigger } from './SheetTrigger.vue'
