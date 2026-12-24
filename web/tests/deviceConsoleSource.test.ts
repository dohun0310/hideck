import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import test from 'node:test'
import { parse as parseSfc } from '@vue/compiler-sfc'
import { parse, NodeTypes, type ElementNode, type TemplateChildNode } from '@vue/compiler-dom'

function template(path: string) {
  const source = readFileSync(new URL(`../src/${path}.vue`, import.meta.url), 'utf8')
  const { descriptor } = parseSfc(source)
  return parse(descriptor.template!.content)
}

function elements(nodes: TemplateChildNode[], tag: string): ElementNode[] {
  return nodes.flatMap(node => node.type === NodeTypes.ELEMENT
    ? [...(node.tag === tag ? [node] : []), ...elements(node.children, tag)]
    : [])
}

function binding(node: ElementNode | undefined, name: string) {
  const prop = node?.props.find(p => p.type === NodeTypes.DIRECTIVE && p.arg?.type === NodeTypes.SIMPLE_EXPRESSION && p.arg.content === name)
  return prop?.type === NodeTypes.DIRECTIVE && prop.exp?.type === NodeTypes.SIMPLE_EXPRESSION ? prop.exp.content : undefined
}

test('dashboard offers a device status list before focused diagnostics and traffic', () => {
  const { children } = template('views/Dashboard')
  const rows = elements(children, 'ol')
  assert.equal(rows.length, 1, 'fleet should be one ordered status list')
  assert.equal(binding(elements(rows[0].children, 'li')[0], 'key'), 'dev.id')
  assert.ok(rows[0].loc.start.offset < elements(children, 'ConnectionFocusStage')[0].loc.start.offset)
  assert.ok(rows[0].loc.start.offset < elements(children, 'TrafficAnalysisPanel')[0].loc.start.offset)
})

test('dashboard rows offer separate keyboard actions for selecting and opening a device', () => {
  const { children } = template('components/DeviceCard')
  const buttons = elements(children, 'button')
  assert.equal(binding(buttons.find(button => binding(button, 'aria-pressed')), 'click'), "emit('select')")
  assert.equal(binding(buttons.find(button => binding(button, 'click') === "emit('open')"), 'aria-label'), "`${t('dashboard.openWorkspace')}: ${presentation.displayName}`")
})

test('device rail announces the current device in a semantic ordered list', () => {
  const { children } = template('components/DeviceListPanel')
  const list = elements(children, 'ol')[0]
  assert.ok(list, 'managed devices should render as an ordered list')
  const item = elements(list.children, 'li')[0]
  assert.equal(binding(item, 'key'), 'd.id')
  const row = elements(item.children, 'button')[0]
  assert.equal(binding(row, 'aria-current'), "selectedId === d.id ? 'true' : undefined")
  assert.equal(binding(row, 'click'), "emit('select-device', d.id)")
})

test('readiness diagnostics render state as visible text, not just an icon or accessible label', () => {
  for (const [path, expression] of [
    ['ConnectionFocusStage', 'stageStatusLabel(stage.ready)'],
    ['DeviceOverviewConnectionStage', 'stageLabel(stage.ready)']
  ]) {
    const { children } = template(`components/${path}`)
    const labels = elements(children, 'li')
    assert.ok(labels.some(label => label.loc.source.includes(`: ${expression} }}`)), `${path}: each path step needs a visible state`)
  }
})

test('detail has a named region and keeps service tabs and gated operations', () => {
  const { children } = template('views/Devices')
  const region = elements(children, 'section').find(node => node.props.some(prop => prop.type === NodeTypes.ATTRIBUTE && prop.name === 'aria-labelledby' && prop.value?.content === 'device-workspace-title'))
  assert.ok(region)
  const { children: header } = template('components/DeviceDetailHeader')
  assert.ok(elements(header, 'h2').some(node => node.props.some(prop => prop.type === NodeTypes.ATTRIBUTE && prop.name === 'id' && prop.value?.content === 'device-workspace-title')))
  assert.deepEqual(elements(region.children, 'TabsContent').map(node => node.props.find(prop => prop.type === NodeTypes.ATTRIBUTE && prop.name === 'value')?.loc.source), [
    'value="overview"', 'value="esim"', 'value="at"', 'value="ussd"', 'value="card"', 'value="config"'
  ])
  const actions = elements(header, 'Button')
  assert.equal(binding(actions.find(node => binding(node, 'click') === "emit('rotateIp')"), 'disabled'), '!device.network_connected')
  assert.equal(binding(actions.find(node => binding(node, 'click') === "emit('reconnectVowifi')"), 'loading'), 'reconnecting')
})

test('device-owned workspace sections use flat treatment across pending states and operation tabs', () => {
  for (const component of ['DeviceDetailLoading', 'DeviceEsimTab', 'DeviceAtTab', 'DeviceUssdTab', 'DeviceConfigTab', 'CardPolicyPanel', 'MBNPanel', 'DeviceAddDialog', 'OperatorSelectionDialog']) {
    const source = readFileSync(new URL(`../src/components/${component}.vue`, import.meta.url), 'utf8')
    const { descriptor } = parseSfc(source)
    assert.doesNotMatch(descriptor.template!.content, /(?:ui-glass-border|glass-modal|ui-card|ui-panel-muted)/, component)
    assert.doesNotMatch(descriptor.styles.map(style => style.content).join('\n'), /gradient\(|backdrop-filter\s*:/, component)
  }
})
