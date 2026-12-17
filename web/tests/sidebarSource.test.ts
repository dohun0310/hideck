import assert from 'node:assert/strict'
import { readdirSync, readFileSync } from 'node:fs'
import { join } from 'node:path'
import test from 'node:test'
import { fileURLToPath } from 'node:url'

const source = (path: string) => readFileSync(new URL(path, import.meta.url), 'utf8')
const shell = source('../src/layouts/AuthenticatedShell.vue')
const sidebarNav = source('../src/components/SidebarNav.vue')
const koCatalog = source('../src/i18n/ko.ts')
const enCatalog = source('../src/i18n/en.ts')
const sourceRoot = fileURLToPath(new URL('../src', import.meta.url))

function sourceFiles(directory: string): string[] {
  return readdirSync(directory, { withFileTypes: true }).flatMap(entry => {
    const path = join(directory, entry.name)
    if (entry.isDirectory()) return sourceFiles(path)
    return /\.(vue|ts)$/.test(entry.name) ? [path] : []
  })
}

test('the sidebar shows a plain wordmark without a lettermark tile', () => {
  assert.match(shell, /<span class="sidebar-brand-title">HiDeck<\/span>/)
  assert.doesNotMatch(shell, /sidebar-brand-icon/)
})

test('the sidebar groups destinations under section titles in both locales', () => {
  for (const group of ['groupOverview', 'groupCommunication', 'groupAutomation', 'groupSystem']) {
    assert.match(shell, new RegExp(`t\\('nav\\.${group}'\\)`))
    assert.match(koCatalog, new RegExp(`${group}: '`))
    assert.match(enCatalog, new RegExp(`${group}: '`))
  }
  assert.match(sidebarNav, /v-for="group in groups"/)
  assert.match(sidebarNav, /<h2 :id="`\$\{idPrefix\}-\$\{group\.key\}`" class="nav-group-title">/)
})

test('desktop navigation is text only and has no collapse mode', () => {
  assert.doesNotMatch(sidebarNav, /item\.icon/)
  assert.doesNotMatch(shell, /sidebar_collapsed|is-collapsed|collapseSidebar|expandSidebar/)
})

test('the shell drops decorative status and duplicated controls', () => {
  assert.doesNotMatch(shell, /nav\.live|service-state/)
  assert.doesNotMatch(shell, /toggleLocale|locale-control|sidebar-account/)
  assert.match(shell, /class="sidebar-logout"[^>]*@click="handleLogout"/)
})

test('every icon comes from lucide', () => {
  const legacy = sourceFiles(sourceRoot)
    .filter(path => /@vicons\/|@element-plus\/icons-vue/.test(readFileSync(path, 'utf8')))
    .map(path => path.slice(sourceRoot.length + 1))
  assert.deepEqual(legacy, [])
})
