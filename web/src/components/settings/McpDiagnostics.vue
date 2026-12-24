<script setup lang="ts">
import { Button } from '../ui/button'
import { ref } from 'vue'
import { t } from '../../i18n'
import { mcpService, type McpDiagnostics } from '../../services/mcp'
import { errorMessage } from '../../services/http'
import { formatDeviceDateTime } from '../../utils/deviceTime'

const checking = ref(false)
const error = ref('')
const diagnostics = ref<McpDiagnostics>()

async function check() {
  if (checking.value) return
  checking.value = true
  error.value = ''
  diagnostics.value = undefined
  try { diagnostics.value = await mcpService.diagnostics() }
  catch (cause) { error.value = errorMessage(cause, t('settingsIntegrations.mcpDiagnostics.checkFailed')) }
  finally { checking.value = false }
}
</script>

<template>
  <div class="mcp-diagnostics" :aria-label="t('settingsIntegrations.mcpDiagnostics.title')" :aria-busy="checking">
    <Button variant="outline" :loading="checking" :disabled="checking" @click="check">{{ t('settingsIntegrations.mcpDiagnostics.check') }}</Button>
    <p v-if="error" class="diagnostic-error" role="alert">{{ error }}</p>
    <div v-if="diagnostics" class="diagnostic-result" role="status">
      <p>{{ diagnostics.message }}</p>
      <p class="diagnostic-detail">{{ t('settingsIntegrations.mcpDiagnostics.checkedAt', { time: formatDeviceDateTime(diagnostics.checked_at) }) }}</p>
      <p v-if="diagnostics.initialized" class="diagnostic-detail">
        {{ t('settingsIntegrations.mcpDiagnostics.toolSummary', { total: diagnostics.tool_count, schemas: diagnostics.output_schema_count, version: diagnostics.version }) }}
      </p>
      <p class="diagnostic-detail">{{ t('settingsIntegrations.mcpDiagnostics.scope') }}</p>
      <ul v-if="diagnostics.tokens.length" class="diagnostic-tokens" :aria-label="t('settingsIntegrations.mcpDiagnostics.tokenActivity')">
        <li v-for="token in diagnostics.tokens" :key="token.id">
          <strong>{{ token.revoked ? t('settingsIntegrations.mcpDiagnostics.revoked', { name: token.name }) : token.name }}</strong>
          <span v-if="token.activity">{{ t('settingsIntegrations.mcpDiagnostics.lastRequest', { time: formatDeviceDateTime(token.activity.last_request_at) }) }}</span>
          <span v-else>{{ t('settingsIntegrations.mcpDiagnostics.noRequests') }}</span>
          <span v-if="token.activity?.last_tool">
            {{ token.activity.last_tool.name }} · {{ token.activity.last_tool.failed ? t('settingsIntegrations.mcpDiagnostics.callFailed') : t('settingsIntegrations.mcpDiagnostics.callSucceeded') }} · {{ token.activity.last_tool.duration_ms }} ms · {{ formatDeviceDateTime(token.activity.last_tool.at) }}
          </span>
        </li>
      </ul>
      <p class="diagnostic-detail">{{ t('settingsIntegrations.mcpDiagnostics.statusHelp') }}</p>
      <p class="diagnostic-detail">{{ t('settingsIntegrations.mcpDiagnostics.callHelp') }}</p>
    </div>
  </div>
</template>

<style scoped>
.mcp-diagnostics { margin-top: 20px; padding-top: 16px; border-top: 1px solid var(--ui-border); }
.diagnostic-result { margin-top: 12px; overflow-wrap: anywhere; font-size: 13px; line-height: 1.6; }
.diagnostic-result p + p { margin-top: 8px; }
.diagnostic-detail { color: var(--ui-text-muted); }
.diagnostic-error { margin-top: 12px; color: var(--destructive); }
.diagnostic-tokens { display: grid; gap: 12px; margin: 12px 0; list-style: none; }
.diagnostic-tokens li { display: grid; gap: 4px; }
.diagnostic-tokens span { color: var(--ui-text-muted); }
@media (max-width: 640px) { .mcp-diagnostics > button { min-height: 44px; } }
</style>
