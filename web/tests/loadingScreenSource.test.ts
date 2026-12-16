import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import test from 'node:test'

const source = readFileSync(new URL('../src/components/LoadingScreen.vue', import.meta.url), 'utf8')

test('loading state uses a lightweight workspace surface instead of a notification card', () => {
  assert.match(source, /class="loading-screen" role="status" aria-live="polite"/)
  assert.match(source, /class="loading-state"/)
  assert.match(source, /class="loading-indicator" aria-hidden="true"/)
})

test('only the indicator moves, briefly, and it stays static under reduced motion', () => {
  assert.match(source, /@keyframes loading-turn\s*\{[^}]*transform: rotate\(360deg\)/s)
  assert.doesNotMatch(source, /animation:[^;]*infinite/)
  assert.match(source, /@media \(prefers-reduced-motion: reduce\)[\s\S]*\.loading-indicator \{ animation: none;/)
})
