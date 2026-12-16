import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import test from 'node:test'
import { parse } from '@vue/compiler-sfc'
import { NodeTypes, type ElementNode, type TemplateChildNode } from '@vue/compiler-core'

function workspace(path: string) {
  const filename = `${path}.vue`
  const source = readFileSync(new URL(`../src/${filename}`, import.meta.url), 'utf8')
  const { descriptor, errors } = parse(source, { filename })
  assert.deepEqual(errors, [])
  assert.ok(descriptor.template?.ast)
  const children = (nodes: TemplateChildNode[]): ElementNode[] =>
    nodes.flatMap(node => node.type === NodeTypes.ELEMENT ? [node, ...children(node.children)] : [])
  return { nodes: children(descriptor.template.ast.children), css: descriptor.styles.map(style => style.content).join('\n') }
}

function attr(node: ElementNode, name: string) {
  const prop = node.props.find(prop => prop.type === NodeTypes.ATTRIBUTE && prop.name === name)
  return prop?.type === NodeTypes.ATTRIBUTE ? prop.value?.content : undefined
}

function hasClass(node: ElementNode, name: string) {
  return attr(node, 'class')?.split(/\s+/).includes(name)
}

test('settings navigation links to every named form section without a marketing stage', () => {
  const { nodes } = workspace('views/Settings')
  const nav = nodes.find(node => node.tag === 'nav')
  assert.ok(nav)
  const jump = nav.children.find(node => node.type === NodeTypes.ELEMENT && node.tag === 'button')
  assert.ok(jump)
  assert.match(jump.loc.source, /:aria-controls="section.id"[\s\S]*@click="goToSection\(section.id\)"/)
  const ids = ['password-settings', 'system-settings', 'mcp-settings', 'archive-settings', 'notification-settings']
  const script = readFileSync(new URL('../src/views/Settings.vue', import.meta.url), 'utf8')
  for (const id of ids) {
    assert.ok(script.includes(`{ id: '${id}', title:`))
    const target = nodes.find(node => attr(node, 'id') === id)
    assert.equal(target?.tag, 'section')
    assert.ok(target && attr(target, 'aria-labelledby'))
    assert.equal(attr(target, 'tabindex'), '-1')
  }
  assert.match(script, /section\?\.focus\(\{ preventScroll: true \}\)[\s\S]*section\?\.scrollIntoView/)
  assert.ok(!nodes.some(node => node.tag === 'WorkspaceStage'))
})

test('logs keep filtering and stream actions above one keyboard-scrollable output region', () => {
  const { nodes, css } = workspace('views/Logs')
  const toolbar = nodes.find(node => hasClass(node, 'logs-toolbar'))
  const output = nodes.find(node => attr(node, 'ref') === 'logContainer')
  assert.ok(toolbar && output)
  assert.ok(toolbar.loc.start.offset < output.loc.start.offset)
  assert.match(toolbar.loc.source, /v-model="levelFilter"[\s\S]*v-model="searchQuery"/)
  for (const action of ['togglePause', 'exportLogs', 'clearLogs']) assert.ok(toolbar.loc.source.includes(`@click="${action}"`))
  assert.equal(attr(output, 'tabindex'), '0')
  assert.equal(attr(output, 'aria-labelledby'), 'logs-output-title')
  assert.match(css, /\.log-message[^{]*\{[^}]*white-space: pre-wrap;[^}]*overflow-wrap: anywhere;/)
})

test('task selection and detail remain adjacent named areas without a glow card', () => {
  const { nodes } = workspace('views/AutomaticTasks')
  const workspaceArea = nodes.find(node => hasClass(node, 'automation-shell'))
  assert.ok(workspaceArea)
  assert.ok(!hasClass(workspaceArea, 'ui-workspace-glow'))
  const regions = workspaceArea.children.filter(node => node.type === NodeTypes.ELEMENT)
  assert.deepEqual(regions.map(node => node.tag), ['AutomaticTaskList', 'AutomaticTaskDetail'])
  assert.match(regions[0].loc.source, /@select="selectTask"/)
  assert.match(regions[1].loc.source, /v-if="selectedTask"[\s\S]*@close="closeDetail"/)
})

test('task row keyboard activation does not consume switch or action button events', () => {
  const { nodes } = workspace('components/automation/AutomaticTaskList')
  const row = nodes.find(node => hasClass(node, 'task-item'))
  assert.ok(row)
  assert.match(row.loc.source, /@keydown\.self="selectFromKeyboard\(\$event, task\)"/)
  assert.ok(row.loc.source.includes('tabindex="0"'))
})

test('command history is a named workspace between the device toolbar and composer', () => {
  const { nodes } = workspace('components/commands/CommandChat')
  const history = nodes.find(node => node.tag === 'section' && hasClass(node, 'command-history'))
  assert.ok(history)
  assert.equal(attr(history, 'aria-labelledby'), 'command-history-title')
  assert.match(history.loc.source, /<CommandTimeline/)
  const toolbar = nodes.find(node => node.tag === 'header')
  const composer = nodes.find(node => node.tag === 'CommandComposer')
  assert.ok(toolbar && composer)
  assert.ok(toolbar.loc.end.offset <= history.loc.start.offset)
  assert.ok(composer.loc.start.offset > history.loc.end.offset)
})

test('proxy modes use text navigation and inventories use labelled data tables', () => {
  const modes = workspace('components/proxy/ProxyModeSwitch').nodes
  assert.equal(modes[0].tag, 'nav')
  assert.ok(!modes.some(node => node.tag === 'small' || node.tag === 'svg' || node.tag === 'el-icon'))
  const shell = workspace('components/proxy/ProxyInventoryShell').nodes
  assert.ok(shell.some(node => node.tag === 'h2' && node.loc.source.includes(':id="titleId"')))
  for (const mode of ['Upstream', 'Outbound']) {
    const inventory = workspace(`components/proxy/Proxy${mode}Inventory`).nodes
    const titleId = attr(inventory[0], 'title-id')
    const table = inventory.find(node => node.tag === 'table')
    assert.ok(titleId && table)
    assert.equal(attr(table, 'aria-labelledby'), titleId)
  }
})

test('UT services group the existing save actions in three plain form sections', () => {
  const { nodes, css } = workspace('views/UtServices')
  const areas = nodes.filter(node => node.tag === 'section' && hasClass(node, 'ut-service'))
  assert.deepEqual(areas.map(node => attr(node, 'aria-labelledby')), ['ut-cdiv-title', 'ut-oir-title', 'ut-barring-title'])
  for (const [index, kinds] of [['cdiv'], ['oir'], ['icb', 'ocb']].entries()) {
    for (const kind of kinds) assert.ok(areas[index].loc.source.includes(`@click="save('${kind}',`))
  }
  assert.doesNotMatch(css, /gradient\(|backdrop-filter/)
})
