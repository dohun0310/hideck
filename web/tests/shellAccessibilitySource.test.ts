import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import test from 'node:test'

const shell = readFileSync(new URL('../src/layouts/AuthenticatedShell.vue', import.meta.url), 'utf8')
const sidebarNav = readFileSync(new URL('../src/components/SidebarNav.vue', import.meta.url), 'utf8')

test('authenticated navigation exposes real links and a readable current-page state', () => {
  assert.match(sidebarNav, /<RouterLink\b[^>]*v-for="item in group\.items"[^>]*:to="item.index"/s)
  assert.match(shell, /<RouterLink\b[^>]*v-for="item in mobileMenuItems"[^>]*:to="item.index"/s)
  assert.match(shell, /<nav\b[^>]*:aria-label/)
  assert.match(sidebarNav, /\.nav-link\[aria-current="page"\]\s*\{[^}]*var\(--ui-selected\)/)
})

test('query-only workspace navigation preserves the mounted page and main scroll', () => {
  assert.match(shell, /:key="r\.path"/)
  assert.match(shell, /watch\(\s*\(\) => route\.path,[\s\S]*?mainContent\.value\.scrollTop = 0/)
  assert.doesNotMatch(shell, /:key="r\.fullPath"/)
})

test('the mobile navigation is named and closing it has a keyboard focus destination', () => {
  assert.match(shell, /<SheetTitle>\{\{ t\('nav.mobileNav'\) \}\}<\/SheetTitle>/)
  assert.match(shell, /@closed="restoreDrawerFocus"/)
  assert.match(shell, /function restoreDrawerFocus\([^)]*\) \{[\s\S]*?\.focus\(/)
  assert.match(shell, /<main\b[^>]*tabindex="-1"/)
})
