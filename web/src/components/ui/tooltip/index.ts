// Tooltip on reka-ui with the d3h1 look.
//
// <el-tooltip content="Text" placement="top"> becomes
//   <Tooltip><TooltipTrigger as-child><Button /></TooltipTrigger>
//   <TooltipContent side="top">Text</TooltipContent></Tooltip>
// placement top-start/bottom-end map to side + align="start|end". The trigger must be focusable
// (use as-child on a button) so keyboard users get the tooltip too. Tooltip creates its own
// TooltipProvider when none is mounted above it; mount one TooltipProvider near the app root to
// share the open delay between neighbours.
export { default as Tooltip } from './Tooltip.vue'
export { default as TooltipContent } from './TooltipContent.vue'
export { default as TooltipProvider } from './TooltipProvider.vue'
export { default as TooltipTrigger } from './TooltipTrigger.vue'
