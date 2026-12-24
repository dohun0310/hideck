// Like reka TabsContent, CollapsibleContent unmounts its slot while closed; pass `:unmount-on-hide="false"` on
// <Collapsible> (or `force-mount` on the content) to keep it mounted and hidden instead.
export { default as Collapsible } from './Collapsible.vue'
export { default as CollapsibleContent } from './CollapsibleContent.vue'
export { default as CollapsibleTrigger } from './CollapsibleTrigger.vue'
