// Dropdown menu on reka-ui with the d3h1 look.
//
// <el-dropdown @command="run"> + <el-dropdown-item command="a" :disabled divided> becomes
//   <DropdownMenu><DropdownMenuTrigger as-child><Button /></DropdownMenuTrigger>
//   <DropdownMenuContent align="end"><DropdownMenuItem :disabled @select="run('a')" />
//   <DropdownMenuSeparator /> ...</DropdownMenuContent></DropdownMenu>
// placement maps to side + align on DropdownMenuContent. Menus open on click or keyboard only;
// trigger="hover" has no equivalent.
export { default as DropdownMenu } from './DropdownMenu.vue'
export { default as DropdownMenuCheckboxItem } from './DropdownMenuCheckboxItem.vue'
export { default as DropdownMenuContent } from './DropdownMenuContent.vue'
export { default as DropdownMenuGroup } from './DropdownMenuGroup.vue'
export { default as DropdownMenuItem } from './DropdownMenuItem.vue'
export { default as DropdownMenuLabel } from './DropdownMenuLabel.vue'
export { default as DropdownMenuPortal } from './DropdownMenuPortal.vue'
export { default as DropdownMenuRadioGroup } from './DropdownMenuRadioGroup.vue'
export { default as DropdownMenuRadioItem } from './DropdownMenuRadioItem.vue'
export { default as DropdownMenuSeparator } from './DropdownMenuSeparator.vue'
export { default as DropdownMenuShortcut } from './DropdownMenuShortcut.vue'
export { default as DropdownMenuSub } from './DropdownMenuSub.vue'
export { default as DropdownMenuSubContent } from './DropdownMenuSubContent.vue'
export { default as DropdownMenuSubTrigger } from './DropdownMenuSubTrigger.vue'
export { default as DropdownMenuTrigger } from './DropdownMenuTrigger.vue'
