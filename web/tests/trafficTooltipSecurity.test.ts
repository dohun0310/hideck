import assert from 'node:assert/strict'
import { readFile } from 'node:fs/promises'
import test from 'node:test'

const source = await readFile(new URL('../src/components/TrafficAnalysisPanel.vue', import.meta.url), 'utf8')

test('traffic formatter does not build markup from device labels or chart data', () => {
  assert.doesNotMatch(source, /(?:return|=|\+=)\s*`<div/)
  assert.match(source, /textContent = text/)
})

const auth = await readFile(new URL('../src/stores/auth.ts', import.meta.url), 'utf8')
test('login does not write credential-bearing errors to the browser console', () => {
  assert.doesNotMatch(auth, /console\.error\(e\)/)
})
