import { mcpUi } from '../i18n/messages/mcpUi'

export type McpClientId = 'codex' | 'claude-code' | 'cursor' | 'gemini-cli' | 'hermes' | 'dsh' | 'pi' | 'grok-build'

type McpClient = {
  readonly id: McpClientId
  readonly name: string
  readonly configPath: string
  readonly format: 'TOML' | 'JSON' | 'YAML'
    readonly docsUrl: string
}

export const MCP_TOKEN_PLACEHOLDER = '<MCP_TOKEN>'
// Covers HiDeck's existing five-minute eSIM download operation.
const TOOL_TIMEOUT_SECONDS = 360
const MILLISECONDS_PER_SECOND = 1000

export const MCP_CLIENTS: readonly McpClient[] = [
  {
    id: 'codex', name: 'Codex', configPath: '~/.codex/config.toml', format: 'TOML',
    docsUrl: 'https://learn.chatgpt.com/docs/extend/mcp'
  },
  {
    id: 'claude-code', name: 'Claude Code', configPath: '~/.claude.json', format: 'JSON',
    docsUrl: 'https://code.claude.com/docs/en/mcp'
  },
  {
    id: 'cursor', name: 'Cursor', configPath: '~/.cursor/mcp.json', format: 'JSON',
    docsUrl: 'https://cursor.com/docs/context/mcp'
  },
  {
    id: 'gemini-cli', name: 'Gemini CLI', configPath: '~/.gemini/settings.json', format: 'JSON',
    docsUrl: 'https://geminicli.com/docs/tools/mcp-server/'
  },
  {
    id: 'hermes', name: 'Hermes Agent', configPath: '~/.hermes/config.yaml', format: 'YAML',
    docsUrl: 'https://hermes-agent.nousresearch.com/docs/user-guide/features/mcp'
  },
  {
    id: 'dsh', name: 'DeepSeek dsh', configPath: '$DSH_HOME/cordis.patch.yml', format: 'YAML',
    docsUrl: 'https://github.com/deepseek-ai/deepseek-harness/blob/master/packages/mcp/mcp-client/README.md'
  },
  {
    id: 'pi', name: 'Pi Agent', configPath: '~/.pi/agent/mcp.json', format: 'JSON',
    docsUrl: 'https://github.com/earendil-works/pi/blob/main/packages/coding-agent/docs/mcp.md'
  },
  {
    id: 'grok-build', name: 'Grok Build', configPath: '~/.grok/config.toml', format: 'TOML',
    docsUrl: 'https://docs.x.ai/build/features/mcp-servers'
  }
]

type ConnectionInput = { readonly endpoint: string; readonly token?: string }

export function getMcpClient(id: McpClientId): McpClient {
  const client = MCP_CLIENTS.find(client => client.id === id)
  if (!client) throw new Error(mcpUi().unknownClient(id))
  return client
}

export function buildMcpClientConfig(id: McpClientId, input: ConnectionInput): string {
  const authorization = `Bearer ${input.token || MCP_TOKEN_PLACEHOLDER}`
  const headers = { Authorization: authorization }
  if (id === 'codex' || id === 'grok-build') {
    const headerField = id === 'codex' ? 'http_headers' : 'headers'
    return [
      '[mcp_servers.hideck]', `url = ${JSON.stringify(input.endpoint)}`,
      `tool_timeout_sec = ${TOOL_TIMEOUT_SECONDS}`,
      `${headerField} = { Authorization = ${JSON.stringify(authorization)} }`
    ].join('\n')
  }
  if (id === 'hermes') {
    return [
      'mcp_servers:', '  hideck:', `    url: ${JSON.stringify(input.endpoint)}`,
      `    timeout: ${TOOL_TIMEOUT_SECONDS}`, '    headers:', `      Authorization: ${JSON.stringify(authorization)}`
    ].join('\n')
  }
  if (id === 'dsh') {
    return [
      '- insert:', '    - id: mcp-hideck', '      name: "@deepseek-ai/dsh-mcp-client"',
      '      config:', '        serverName: hideck', '        transport: streamable-http',
      `        url: ${JSON.stringify(input.endpoint)}`, `        toolCallTimeoutMs: ${TOOL_TIMEOUT_SECONDS * MILLISECONDS_PER_SECOND}`,
      '        headers:', `          Authorization: ${JSON.stringify(authorization)}`
    ].join('\n')
  }
  const server = jsonServerConfig(id, { url: input.endpoint, headers })
  return JSON.stringify({ mcpServers: { hideck: server } }, null, 2)
}

function jsonServerConfig(id: McpClientId, server: { url: string; headers: { Authorization: string } }) {
  switch (id) {
    case 'claude-code': return { type: 'http', ...server }
    case 'cursor': return server
    case 'gemini-cli': return { httpUrl: server.url, headers: server.headers, timeout: TOOL_TIMEOUT_SECONDS * MILLISECONDS_PER_SECOND }
    case 'pi': return { ...server, timeout: TOOL_TIMEOUT_SECONDS }
    default: throw new Error(mcpUi().notJson(id))
  }
}

export function buildMcpAgentInstructions(id: McpClientId, input: ConnectionInput): string {
  const client = getMcpClient(id)
  const ui = mcpUi()
  const help = ui.clients[client.id as keyof typeof ui.clients]
  return [
    ui.configure(client.name),
    ui.endpoint(input.endpoint),
    ui.transport,
    ui.checkDocs(client.docsUrl),
    ui.defaultPath(client.configPath),
    help.hint,
    ui.merge,
    ...(input.token ? [] : [ui.placeholder(MCP_TOKEN_PLACEHOLDER)]),
    ui.tokenSafety,
    ui.access,
    '', `\`\`\`${client.format.toLowerCase()}`, buildMcpClientConfig(id, input), '```', '',
    help.verify,
    ui.verify,
    ui.phoneAudio
  ].join('\n')
}

// Keep the original generic JSON helper available to existing callers.
export function mcpClientConfig(endpoint: string, token?: string) {
  return buildMcpClientConfig('claude-code', { endpoint, token })
}
