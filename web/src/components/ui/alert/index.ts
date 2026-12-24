import type { VariantProps } from 'class-variance-authority'
import { cva } from 'class-variance-authority'

// <el-alert :title type closable show-icon> -> <Alert :title :variant :closable show-icon>.
// type error -> destructive; success/warning/info keep their names.
export { default as Alert } from './Alert.vue'
export { default as AlertDescription } from './AlertDescription.vue'
export { default as AlertTitle } from './AlertTitle.vue'

export const alertVariants = cva(
  'relative grid w-full grid-cols-[0_1fr] items-start gap-y-0.5 rounded-lg border px-4 py-3 text-sm has-[>svg]:grid-cols-[calc(var(--spacing)*4)_1fr] has-[>svg]:gap-x-3 [&>svg]:size-4 [&>svg]:translate-y-0.5 [&>svg]:text-current',
  {
    variants: {
      variant: {
        default: 'bg-card text-card-foreground',
        destructive:
          'bg-card text-destructive *:data-[slot=alert-description]:text-destructive/90 [&>svg]:text-current',
        warning:
          'border-orange-300 bg-orange-50 text-orange-800 *:data-[slot=alert-description]:text-orange-800/90 dark:border-orange-800 dark:bg-orange-900 dark:text-orange-200 dark:*:data-[slot=alert-description]:text-orange-200/90',
        success:
          'border-green-300 bg-green-50 text-green-800 *:data-[slot=alert-description]:text-green-800/90 dark:border-green-800 dark:bg-green-900 dark:text-green-200 dark:*:data-[slot=alert-description]:text-green-200/90',
        info:
          'border-blue-300 bg-blue-50 text-blue-800 *:data-[slot=alert-description]:text-blue-800/90 dark:border-blue-800 dark:bg-blue-900 dark:text-blue-200 dark:*:data-[slot=alert-description]:text-blue-200/90'
      }
    },
    defaultVariants: {
      variant: 'default'
    }
  }
)

export type AlertVariants = VariantProps<typeof alertVariants>
