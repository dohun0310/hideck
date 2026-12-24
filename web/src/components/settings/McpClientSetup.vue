<script setup lang="ts">
import { Button } from '../ui/button'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '../ui/select'
import { computed, ref, useId } from 'vue'
import { MCP_TOKEN_PLACEHOLDER, MCP_CLIENTS, buildMcpAgentInstructions, buildMcpClientConfig, getMcpClient, type McpClientId } from '../../services/mcp-clients'
import { mcpUi } from '../../i18n/messages/mcpUi'
import { copyToClipboard } from '../../utils/clipboard'

const props = defineProps<{ endpoint: string; token?: string }>()
const selected = defineModel<McpClientId>({ required: true })
const selectorId = useId()
const copyError = ref('')
const client = computed(() => getMcpClient(selected.value))
const config = computed(() => buildMcpClientConfig(selected.value, props))
const instructions = computed(() => buildMcpAgentInstructions(selected.value, props))
const hint = computed(() => mcpUi().clients[client.value.id as keyof ReturnType<typeof mcpUi>['clients']].hint)

async function copy(value: string) {
  copyError.value = ''
  if (!await copyToClipboard(value)) copyError.value = mcpUi().copyFailed
}
</script>

<template>
  <div class="mcp-client-setup">
    <label class="mcp-client-label" :for="selectorId">{{ mcpUi().clientLabel }}</label>
    <Select v-model="selected">
      <SelectTrigger :id="selectorId" :aria-label="mcpUi().selectClient" class="mcp-client-select">
        <SelectValue />
      </SelectTrigger>
      <SelectContent>
        <SelectItem v-for="option in MCP_CLIENTS" :key="option.id" :value="option.id">{{ option.name }}</SelectItem>
      </SelectContent>
    </Select>
    <p class="mcp-client-path">{{ mcpUi().configFile }} <code>{{ client.configPath }}</code></p>
    <p class="mcp-client-hint">{{ hint }} <a :href="client.docsUrl" target="_blank" rel="noopener noreferrer">{{ mcpUi().officialDocs }}</a></p>
    <p v-if="!token" class="mcp-client-hint">{{ mcpUi().replaceToken(MCP_TOKEN_PLACEHOLDER) }}</p>
    <pre class="mcp-client-config" tabindex="0" :aria-label="mcpUi().configLabel(client.name, client.format)">{{ config }}</pre>
    <div class="mcp-client-actions">
      <Button variant="outline" @click="copy(config)">{{ token ? mcpUi().copyConfig : mcpUi().copyTemplate }}</Button>
      <Button variant="outline" @click="copy(instructions)">{{ mcpUi().copyForAgent }}</Button>
    </div>
    <p v-if="copyError" class="mcp-client-error" role="alert">{{ copyError }}</p>
  </div>
</template>

<style scoped>
.mcp-client-setup { margin-top: 20px; min-width: 0; }
.mcp-client-label { display: block; margin-bottom: 8px; font-weight: 600; }
.mcp-client-select { width: 100%; max-width: 320px; }
.mcp-client-path { margin: 12px 0 8px; overflow-wrap: anywhere; }
.mcp-client-hint { margin-top: 8px; color: var(--ui-text-muted); font-size: 13px; line-height: 1.6; }
.mcp-client-hint a { color: var(--primary); text-decoration: underline; text-underline-offset: 3px; }
.mcp-client-config { max-height: 340px; overflow: auto; white-space: pre-wrap; overflow-wrap: anywhere; margin: 12px 0; padding: 14px; border: 1px solid var(--ui-border); border-radius: 8px; }
.mcp-client-config:focus-visible { outline: 2px solid var(--ring); outline-offset: 2px; }
code, pre { font-family: var(--font-mono, monospace); }
.mcp-client-actions { display: flex; flex-wrap: wrap; gap: 8px; }
.mcp-client-error { margin-top: 12px; color: var(--destructive); }
@media (max-width: 640px) { .mcp-client-actions > button { min-height: 44px; } }
</style>
