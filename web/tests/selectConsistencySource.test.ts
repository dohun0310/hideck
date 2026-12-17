import assert from 'node:assert/strict'
import { readdirSync, readFileSync } from 'node:fs'
import { join } from 'node:path'
import test from 'node:test'
import { fileURLToPath } from 'node:url'

const sourceRoot = fileURLToPath(new URL('../src', import.meta.url))

function vueFiles(directory: string): string[] {
  return readdirSync(directory, { withFileTypes: true }).flatMap(entry => {
    const path = join(directory, entry.name)
    if (entry.isDirectory()) return vueFiles(path)
    return entry.name.endsWith('.vue') ? [path] : []
  })
}

test('every select control uses the shared Element Plus select', () => {
  const nativeSelects = vueFiles(sourceRoot)
    .filter(path => /<select\b/.test(readFileSync(path, 'utf8')))
    .map(path => path.slice(sourceRoot.length + 1))
  assert.deepEqual(nativeSelects, [])
})
