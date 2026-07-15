<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useSessionStore } from '../stores/session'
import { api } from '../api/client'

const store = useSessionStore()
const mcpTools = ref<any[]>([])

async function loadTools() {
  try {
    const data = await api.listMCPTools() as any
    mcpTools.value = data.tools || []
  } catch {}
}

async function callTool(tool: any) {
  const name = tool.name
  store.addMessage({
    id: `tool-${Date.now()}`,
    session_id: store.currentSessionId || '',
    role: 'assistant',
    content: `🔧 Calling \`${name}\`...`,
  })
  try {
    const result = await api.callMCPTool(name, { project_dir: store.projectDir }) as any
    store.addMessage({
      id: `tool-res-${Date.now()}`,
      session_id: store.currentSessionId || '',
      role: 'assistant',
      content: JSON.stringify(result, null, 2),
    })
  } catch (e: any) {
    store.addMessage({
      id: `tool-err-${Date.now()}`,
      session_id: store.currentSessionId || '',
      role: 'assistant',
      content: `❌ Error: ${e.message}`,
    })
  }
}

onMounted(loadTools)
</script>

<template>
  <aside class="context-panel">
    <h3>MCP Tools</h3>
    <div class="tool-list">
      <div v-for="tool in mcpTools" :key="tool.name" class="tool-item" @click="callTool(tool)">
        <span class="tool-name">{{ tool.name }}</span>
        <span class="tool-desc">{{ tool.description || '' }}</span>
      </div>
    </div>
    <div v-if="mcpTools.length === 0" class="empty-tools">
      <p>No MCP tools available</p>
      <p class="hint">Connect yanxi-mcp.exe to enable module management tools</p>
    </div>
  </aside>
</template>

<style scoped>
.context-panel {
  width: 280px;
  background: #fff;
  border-left: 1px solid #e0e0e0;
  padding: 16px;
  overflow-y: auto;
}
h3 { font-size: 14px; font-weight: 600; margin-bottom: 12px; color: #333; }
.tool-list { display: flex; flex-direction: column; gap: 4px; }
.tool-item {
  padding: 8px 10px;
  border-radius: 6px;
  cursor: pointer;
  border: 1px solid transparent;
}
.tool-item:hover { background: #f5f5f7; border-color: #e0e0e0; }
.tool-name { display: block; font-size: 13px; font-weight: 500; color: #007aff; }
.tool-desc { display: block; font-size: 11px; color: #999; margin-top: 2px; }
.empty-tools { text-align: center; padding: 20px; color: #999; font-size: 13px; }
.hint { font-size: 11px; margin-top: 8px; color: #bbb; }
</style>
