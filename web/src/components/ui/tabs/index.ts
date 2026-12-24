import type { VariantProps } from 'class-variance-authority'
import { cva } from 'class-variance-authority'

// Panel mounting (el-tab-pane `lazy`): reka TabsContent unmounts the slot of every inactive tab by default, so
// a pane renders only while it is selected and loses local state when the user switches away. To keep panes
// mounted (hidden with the `hidden` attribute) pass `:unmount-on-hide="false"` on <Tabs>. `force-mount` on a
// single <TabsContent> also keeps it mounted but leaves it visible, so add `class="data-[state=inactive]:hidden"`
// with it. Element Plus `lazy` (render on first visit, then keep) is not built in; combine
// `:unmount-on-hide="false"` with a `v-if` on a "visited" flag when that matters.
export { default as Tabs } from './Tabs.vue'
export { default as TabsContent } from './TabsContent.vue'
export { default as TabsList } from './TabsList.vue'
export { default as TabsTrigger } from './TabsTrigger.vue'

export const tabsListVariants = cva(
  'group/tabs-list inline-flex w-fit items-center justify-center rounded-lg p-[3px] text-muted-foreground group-data-[orientation=horizontal]/tabs:h-9 group-data-[orientation=vertical]/tabs:h-fit group-data-[orientation=vertical]/tabs:flex-col data-[variant=line]:rounded-none',
  {
    variants: {
      variant: {
        default: 'bg-muted',
        line: 'gap-1 bg-transparent'
      }
    },
    defaultVariants: {
      variant: 'default'
    }
  }
)

export type TabsListVariants = VariantProps<typeof tabsListVariants>
