import type { AcceptableValue } from 'reka-ui'
import type { ComputedRef, InjectionKey } from 'vue'

/**
 * Values an option may carry. reka-ui's AcceptableValue has no boolean and rejects an empty-string item,
 * while the app binds numbers, booleans and '' options, so the kit encodes values on the way in and out.
 */
export type SelectOptionValue = string | number | boolean | bigint | Record<string, unknown> | null
export type SelectModelValue = SelectOptionValue | SelectOptionValue[] | undefined

// A private string that stands in for '' inside reka-ui, which reserves '' for "no selection".
const EMPTY = '\u0000hdk-select-empty'

export function encodeSelectValue(value: SelectOptionValue): AcceptableValue {
  return (value === '' ? EMPTY : value) as AcceptableValue
}

export function decodeSelectValue(value: unknown): SelectOptionValue {
  return (value === EMPTY ? '' : value) as SelectOptionValue
}

export function isEmptySelectValue(value: SelectModelValue): boolean {
  if (Array.isArray(value)) return value.length === 0
  return value === undefined || value === null || value === ''
}

export interface SelectKitContext {
  hasValue: ComputedRef<boolean>
  disabled: ComputedRef<boolean>
  clear: () => void
}

export const selectKitContextKey: InjectionKey<SelectKitContext> = Symbol('hdk-select')
