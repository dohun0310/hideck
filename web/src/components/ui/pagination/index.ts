// el-pagination mapping: `v-model:current-page` -> `v-model:page`, `page-size` -> `items-per-page`, `total` ->
// `total`, `pager-count` -> `sibling-count` (pager-count 7 is sibling-count 1, 9 is 2), `layout="prev, pager,
// next"` is the default slot. `show-edges` keeps the first and last page visible. Compose a custom layout from
// the parts inside the default slot, which receives `{ page, pageCount }`.
export { default as Pagination } from './Pagination.vue'
export { default as PaginationContent } from './PaginationContent.vue'
export { default as PaginationEllipsis } from './PaginationEllipsis.vue'
export { default as PaginationFirst } from './PaginationFirst.vue'
export { default as PaginationItem } from './PaginationItem.vue'
export { default as PaginationLast } from './PaginationLast.vue'
export { default as PaginationLink } from './PaginationLink.vue'
export { default as PaginationNext } from './PaginationNext.vue'
export { default as PaginationPrevious } from './PaginationPrevious.vue'
