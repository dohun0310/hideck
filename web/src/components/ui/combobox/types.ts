// Combobox values are strings or numbers. Created entries (allowCreate) are always the typed string.
export type ComboboxValue = string | number

export interface ComboboxOption {
  value: ComboboxValue
  // Shown and searched text; falls back to String(value).
  label?: string
  disabled?: boolean
}

// Mirrors el-option-group: a labeled block of options.
export interface ComboboxOptionGroup {
  label: string
  options: ComboboxOption[]
  disabled?: boolean
}
