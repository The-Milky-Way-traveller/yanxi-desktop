<script setup lang="ts">
import { ref } from 'vue'

const props = defineProps<{
  toolName: string
  args: string
  result: string
  isError?: boolean
}>()

const expanded = ref(false)
</script>

<template>
  <div :class="['tool-call-card', { error: isError }]">
    <div class="tool-header" @click="expanded = !expanded">
      <span class="tool-icon">{{ isError ? '❌' : '🔧' }}</span>
      <span class="tool-name">{{ toolName }}</span>
      <span class="expand-icon">{{ expanded ? '▼' : '▶' }}</span>
    </div>
    <div v-if="expanded" class="tool-body">
      <div class="tool-section">
        <span class="label">Arguments:</span>
        <pre class="code">{{ args }}</pre>
      </div>
      <div v-if="result" class="tool-section">
        <span class="label">Result:</span>
        <pre :class="['code', { 'error-text': isError }]">{{ result }}</pre>
      </div>
    </div>
  </div>
</template>

<style scoped>
.tool-call-card {
  border: 1px solid #e0e0e0;
  border-radius: 8px;
  margin: 8px 0;
  overflow: hidden;
  background: #fafafa;
}
.tool-call-card.error {
  border-color: #ffcdd2;
  background: #fff5f5;
}
.tool-header {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 12px;
  cursor: pointer;
  user-select: none;
}
.tool-header:hover { background: #f0f0f0; }
.tool-icon { font-size: 14px; }
.tool-name { font-size: 13px; font-weight: 500; color: #333; flex: 1; }
.expand-icon { font-size: 10px; color: #999; }
.tool-body { border-top: 1px solid #e0e0e0; padding: 8px 12px; }
.tool-section { margin-bottom: 8px; }
.label { font-size: 11px; font-weight: 600; color: #666; display: block; margin-bottom: 4px; }
.code {
  font-size: 12px;
  font-family: 'SF Mono', 'Fira Code', monospace;
  background: #f5f5f7;
  padding: 8px;
  border-radius: 4px;
  overflow-x: auto;
  white-space: pre-wrap;
  max-height: 200px;
  overflow-y: auto;
}
.error-text { color: #d32f2f; }
</style>
