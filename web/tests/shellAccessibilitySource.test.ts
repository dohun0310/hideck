import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import test from 'node:test'

const shell = readFileSync(new URL('../src/layouts/AuthenticatedShell.vue', import.meta.url), 'utf8')

test('authenticated navigation exposes real links and a readable current-page state', () => {
  for (const collection of ['menuItems', 'mobileMenuItems']) {
    assert.match(shell, new RegExp(`<RouterLink\\b[^>]*v-for="item in ${collection}"[^>]*:to="item.index"`, 's'))
  }
  assert.match(shell, /<nav\b[^>]*:aria-label/)
  assert.match(shell, /\.nav-link\[aria-current="page"\]\s*\{[^}]*var\(--ui-selected\)/)
})

test('query-only workspace navigation preserves the mounted page and main scroll', () => {
  assert.match(shell, /:key="r\.path"/)
  assert.match(shell, /watch\(\s*\(\) => route\.path,[\s\S]*?mainContent\.value\.scrollTop = 0/)
  assert.doesNotMatch(shell, /:key="r\.fullPath"/)
})

test('the mobile navigation is named and closing it has a keyboard focus destination', () => {
  assert.match(shell, /<el-drawer\b[^>]*:title="t\('nav.mobileNav'\)"/s)
  assert.match(shell, /@closed="restoreDrawerFocus"/)
  assert.match(shell, /function restoreDrawerFocus\([^)]*\) \{[\s\S]*?\.focus\(/)
  assert.match(shell, /<main\b[^>]*tabindex="-1"/)
})
