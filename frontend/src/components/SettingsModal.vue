<script setup lang="ts">
import { ref } from 'vue'

const emit = defineEmits<{ (e: 'close'): void }>()

const props = defineProps<{ visible: boolean }>()

const tab = ref<'general' | 'models' | 'mcp'>('general')
const apiKey = ref('')
const provider = ref('anthropic')
const saved = ref(false)

async function saveKey() {
  try {
    const { api } = await import('../api/client')
    await api.saveAPIKey(provider.value, apiKey.value)
    saved.value = true
    setTimeout(() => saved.value = false, 2000)
  } catch {}
}
</script>

<template>
  <Teleport to="body">
    <div v-if="props.visible" class="modal-overlay" @click.self="emit('close')">
      <div class="modal">
        <div class="modal-header">
          <h2>Settings</h2>
          <button class="close-btn" @click="emit('close')">✕</button>
        </div>

        <div class="tabs">
          <button :class="{ active: tab === 'general' }" @click="tab = 'general'">General</button>
          <button :class="{ active: tab === 'models' }" @click="tab = 'models'">Models</button>
          <button :class="{ active: tab === 'mcp' }" @click="tab = 'mcp'">MCP</button>
        </div>

        <div class="tab-content">
          <!-- General -->
          <div v-if="tab === 'general'">
            <p class="desc">Configure your LLM provider API keys.</p>
          </div>

          <!-- Models -->
          <div v-if="tab === 'models'" class="model-settings">
            <label>Provider</label>
            <select v-model="provider">
              <option value="anthropic">Anthropic</option>
              <option value="openai">OpenAI</option>
              <option value="groq">Groq</option>
              <option value="xai">xAI</option>
              <option value="copilot">GitHub Copilot</option>
            </select>

            <label>API Key</label>
            <input v-model="apiKey" type="password" placeholder="sk-..." />

            <button class="save-btn" @click="saveKey">Save</button>
            <span v-if="saved" class="saved-msg">✓ Saved</span>
          </div>

          <!-- MCP -->
          <div v-if="tab === 'mcp'">
            <p class="desc">MCP server: <code>yanxi-mcp.exe</code></p>
            <p class="desc">Set <code>YANXIPRO_MCP_PATH</code> env var for custom path.</p>
          </div>
        </div>
      </div>
    </div>
  </Teleport>
</template>

<style scoped>
.modal-overlay {
  position: fixed; inset: 0;
  background: rgba(0,0,0,0.3);
  display: flex; align-items: center; justify-content: center;
  z-index: 1000;
}
.modal {
  background: #fff;
  border-radius: 12px;
  width: 500px;
  max-height: 80vh;
  overflow-y: auto;
  box-shadow: 0 8px 32px rgba(0,0,0,0.15);
}
.modal-header {
  display: flex; justify-content: space-between; align-items: center;
  padding: 16px 20px;
  border-bottom: 1px solid #e0e0e0;
}
.modal-header h2 { font-size: 18px; font-weight: 600; }
.close-btn {
  border: none; background: none; font-size: 18px; cursor: pointer; color: #999;
}
.tabs {
  display: flex; border-bottom: 1px solid #e0e0e0; padding: 0 20px;
}
.tabs button {
  padding: 10px 16px;
  border: none; background: none;
  cursor: pointer;
  font-size: 13px;
  color: #666;
  border-bottom: 2px solid transparent;
}
.tabs button.active { color: #007aff; border-bottom-color: #007aff; }
.tab-content { padding: 20px; }
.desc { font-size: 13px; color: #666; margin-bottom: 8px; }
.desc code { background: #f5f5f7; padding: 2px 6px; border-radius: 4px; }
.model-settings { display: flex; flex-direction: column; gap: 8px; }
.model-settings label { font-size: 13px; font-weight: 500; color: #333; }
.model-settings select, .model-settings input {
  padding: 8px 10px;
  border: 1px solid #d0d0d0;
  border-radius: 6px;
  font-size: 13px;
  outline: none;
}
.save-btn {
  padding: 8px 16px;
  border: none;
  border-radius: 6px;
  background: #007aff;
  color: #fff;
  cursor: pointer;
  font-size: 13px;
  align-self: flex-start;
}
.saved-msg { color: #2e7d32; font-size: 13px; }
</style>
