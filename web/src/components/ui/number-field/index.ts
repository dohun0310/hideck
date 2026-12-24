import type { VariantProps } from 'class-variance-authority'
import { cva } from 'class-variance-authority'

export { default as NumberField } from './NumberField.vue'
export { default as NumberFieldContent } from './NumberFieldContent.vue'
export { default as NumberFieldDecrement } from './NumberFieldDecrement.vue'
export { default as NumberFieldIncrement } from './NumberFieldIncrement.vue'
export { default as NumberFieldInput } from './NumberFieldInput.vue'
export { default as NumberFieldRoot } from './NumberFieldRoot.vue'

// The frame carries the d3h1 Input look so the buttons sit inside one bordered control.
export const numberFieldContentVariants = cva(
  [
    'relative flex w-full min-w-0 items-center rounded-md border border-input bg-transparent transition-[color,box-shadow] outline-none',
    'has-[input:focus-visible]:border-ring has-[input:focus-visible]:ring-[3px] has-[input:focus-visible]:ring-ring/50',
    'has-[input[aria-invalid=true]]:border-destructive has-[input[aria-invalid=true]]:ring-destructive/20 dark:has-[input[aria-invalid=true]]:ring-destructive/40',
    'has-[input:disabled]:cursor-not-allowed has-[input:disabled]:opacity-50'
  ],
  {
    variants: {
      size: {
        sm: 'h-8',
        default: 'h-9',
        lg: 'h-10'
      }
    },
    defaultVariants: {
      size: 'default'
    }
  }
)

export type NumberFieldVariants = VariantProps<typeof numberFieldContentVariants>
