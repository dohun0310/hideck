import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import test from 'node:test'

function kitSource(path: string) {
  return readFileSync(new URL(`../src/components/ui/${path}`, import.meta.url), 'utf8')
}

test('re-picking the current option of the kit select emits nothing', () => {
  const update = kitSource('select/Select.vue').match(/function update\([\s\S]*?\n}/)?.[0] ?? ''
  assert.match(update, /if \(next === props\.modelValue\) return\n\s+emits\('update:modelValue', next\)\n\s+emits\('change', next\)/)
})

test('an emptied number field keeps its last value instead of writing min', () => {
  const source = kitSource('number-field/NumberField.vue')
  assert.doesNotMatch(source, /valueOnClear/)
  assert.match(source, /:starting-value="model"/)
  assert.match(source, /if \(value !== undefined && value !== model\.value\) model\.value = value/)
})
