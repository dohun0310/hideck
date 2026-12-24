import assert from 'node:assert/strict'
import { readdirSync, readFileSync } from 'node:fs'
import { join } from 'node:path'
import test from 'node:test'
import { fileURLToPath } from 'node:url'

const webRoot = fileURLToPath(new URL('..', import.meta.url))
const sourceRoot = join(webRoot, 'src')
const generated = new Set(['components.d.ts', 'auto-imports.d.ts'])

function sourceFiles(directory: string, extensions: string[]): string[] {
  return readdirSync(directory, { withFileTypes: true }).flatMap(entry => {
    const path = join(directory, entry.name)
    if (entry.isDirectory()) return sourceFiles(path, extensions)
    return extensions.some(extension => entry.name.endsWith(extension)) && !generated.has(entry.name) ? [path] : []
  })
}

function relative(path: string) {
  return path.slice(sourceRoot.length + 1)
}

test('every select control uses the shared kit select', () => {
  const nativeSelects = sourceFiles(sourceRoot, ['.vue'])
    .filter(path => /<select\b/.test(readFileSync(path, 'utf8')))
    .map(relative)
  assert.deepEqual(nativeSelects, [])
})

test('no source file uses Element Plus components, services or styles', () => {
  const leftovers = sourceFiles(sourceRoot, ['.vue', '.ts', '.css', '.scss'])
    .filter(path => {
      const text = readFileSync(path, 'utf8')
      // Kit files name the Element Plus props they replace in comments only.
      const code = path.includes('/components/ui/') ? text.replace(/\/\*[\s\S]*?\*\/|\/\/.*$/gm, '') : text
      return /<el-[a-z]|from ['"]element-plus|ElMessage|ElMessageBox|v-loading|\.el-[a-z]|--el-[a-z]/.test(code)
    })
    .map(relative)
  assert.deepEqual(leftovers, [])
})

test('Element Plus is no longer a dependency or a Vite resolver', () => {
  const manifest = JSON.parse(readFileSync(join(webRoot, 'package.json'), 'utf8'))
  assert.equal(manifest.dependencies?.['element-plus'], undefined)
  assert.doesNotMatch(readFileSync(join(webRoot, 'vite.config.ts'), 'utf8'), /ElementPlus|element-plus/)
})
