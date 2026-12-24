import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import test from 'node:test'

const source = (name: string) => readFileSync(new URL(`../src/${name}`, import.meta.url), 'utf8')
const login = source('views/Login.vue')
const loading = source('components/LoadingScreen.vue')
const stage = source('components/WorkspaceStage.vue')
const styles = source('style.css')

test('the sign-in page leads with the credential heading and retains native form associations', () => {
  assert.equal(login.match(/<h1>[^<]*<\/h1>/)?.[0], "<h1>{{ t('login.title') }}</h1>")
  assert.match(login, /<form\b[^>]*@submit.prevent="handleLogin"/)
  for (const [field, autocomplete] of [['username', 'username'], ['password', 'current-password']]) {
    assert.match(login, new RegExp(`<label for="login-${field}"`))
    assert.match(login, new RegExp(`<input\\b[^>]*id="login-${field}"[^>]*autocomplete="${autocomplete}"`))
  }
  assert.match(login, /v-model:open="passwordChangeOpen"/)
  assert.doesNotMatch(login, /(?:linear|radial)-gradient\(/)
})

test('workspace stage keeps all content outlets without a decorative backdrop', () => {
  for (const slot of ['<slot />', '<slot name="aside" />', '<slot name="actions" />']) {
    assert.ok(stage.includes(slot), slot)
  }
  assert.match(stage, /<h1\b[^>]*>\{\{ title \}\}<\/h1>/)
  assert.doesNotMatch(stage, /(?:linear|radial)-gradient\(/)
})

test('loading announces only localized status text rather than a brand slogan', () => {
  assert.match(loading, /role="status"[^>]*>[\s\S]*\{\{ titleText \}\}[\s\S]*\{\{ subtitleText \}\}/)
  assert.doesNotMatch(loading, /HIDECK CONTROL PLANE|(?:linear|radial)-gradient\(/)
})

test('foundation text and selection indicator meet contrast on the navigation surfaces', () => {
  const light = tokens(styles.match(/:root \{([^}]+)\}/)?.[1] ?? '')
  const dark = { ...light, ...tokens(styles.match(/html\.dark \{([^}]+)\}/)?.[1] ?? '') }
  for (const [mode, theme] of Object.entries({ light, dark })) {
    for (const [fg, bg, min] of [
      ['ui-text-muted', 'ui-bg', 4.5],
      ['ui-nav-muted', 'ui-nav-surface', 4.5],
      ['ui-nav-active', 'ui-selected', 4.5],
      ['ui-accent', 'ui-selected', 3],
      ['ui-primary', 'ui-bg', 3]
    ] as const) {
      const [first, second] = [luminance(resolve(theme, fg)), luminance(resolve(theme, bg))]
      const contrast = (Math.max(first, second) + 0.05) / (Math.min(first, second) + 0.05)
      assert.ok(contrast >= min, `${mode}: ${fg} on ${bg} is ${contrast.toFixed(2)}:1, needs ${min}:1`)
    }
  }
})

function tokens(block: string): Record<string, string> {
  return Object.fromEntries(Array.from(block.matchAll(/--([\w-]+):\s*([^;]+);/g), ([, key, value]) => [key, value.trim()]))
}

function resolve(theme: Record<string, string>, key: string): string {
  const value = theme[key]
  assert.ok(value, key)
  const alias = /^var\(--([\w-]+)\)$/.exec(value)
  return alias ? resolve(theme, alias[1]) : value
}

function luminance(hex: string): number {
  assert.match(hex, /^#[0-9a-f]{6}$/i)
  const rgb = [1, 3, 5].map(offset => parseInt(hex.slice(offset, offset + 2), 16) / 255)
  const linear = rgb.map(channel => channel <= 0.04045 ? channel / 12.92 : ((channel + 0.055) / 1.055) ** 2.4)
  return 0.2126 * linear[0] + 0.7152 * linear[1] + 0.0722 * linear[2]
}
