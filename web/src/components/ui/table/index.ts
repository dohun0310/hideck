// Striped rows (el-table `stripe`): put `class="even:bg-muted/40"` on each <TableRow> in the body; the row hover
// tint still applies on top. A compact table (el-table `size="small"`) is `class="text-xs"` on <Table> plus
// `class="h-8"` on <TableHead> and `class="py-1"` on <TableCell>. Column min widths go on <TableHead>
// (`class="min-w-40"`) since cells do not wrap by default.
export { default as Table } from './Table.vue'
export { default as TableBody } from './TableBody.vue'
export { default as TableCaption } from './TableCaption.vue'
export { default as TableCell } from './TableCell.vue'
export { default as TableEmpty } from './TableEmpty.vue'
export { default as TableFooter } from './TableFooter.vue'
export { default as TableHead } from './TableHead.vue'
export { default as TableHeader } from './TableHeader.vue'
export { default as TableRow } from './TableRow.vue'
