// el-collapse mapping: `<Accordion type="multiple" v-model="openNames">` keeps an array of open item `value`s
// (el-collapse v-model); `type="single" collapsible` is el-collapse `accordion` mode with a string model.
// Closed content is unmounted unless `:unmount-on-hide="false"` is set on <Accordion>.
export { default as Accordion } from './Accordion.vue'
export { default as AccordionContent } from './AccordionContent.vue'
export { default as AccordionItem } from './AccordionItem.vue'
export { default as AccordionTrigger } from './AccordionTrigger.vue'
