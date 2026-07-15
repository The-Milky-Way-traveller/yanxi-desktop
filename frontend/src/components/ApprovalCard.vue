<script setup lang="ts">
import { ref } from 'vue'
import { api } from '../api/client'

const props = defineProps<{
  id: string
  toolName: string
  description: string
  action: string
  path?: string
  sessionId?: string
}>()

const emit = defineEmits<{
  (e: 'resolved', action: 'grant' | 'deny'): void
}>()

const loading = ref(false)

async function grant() {
  loading.value = true
  try {
    await api.grantPermission({
      id: props.id,
      tool_name: props.toolName,
      description: props.description,
      action: props.action,
      path: props.path,
    })
    emit('resolved', 'grant')
  } catch {}
  loading.value = false
}

async function deny() {
  loading.value = true
  try {
    await api.denyPermission({
      id: props.id,
      tool_name: props.toolName,
      description: props.description,
      action: props.action,
      path: props.path,
    })
    emit('resolved', 'deny')
  } catch {}
  loading.value = false
}
</script>

<template>
  <div class="approval-card">
    <div class="approval-header">
      <span class="shield-icon">🛡️</span>
      <span class="approval-title">Permission Request</span>
    </div>
    <div class="approval-body">
      <div class="field"><span class="field-label">Tool:</span> {{ toolName }}</div>
      <div class="field"><span class="field-label">Description:</span> {{ description }}</div>
      <div class="field" v-if="path"><span class="field-label">Path:</span> {{ path }}</div>
      <div class="field"><span class="field-label">Action:</span> <code>{{ action }}</code></div>
    </div>
    <div class="approval-actions">
      <button class="btn-approve" @click="grant" :disabled="loading">✓ Approve</button>
      <button class="btn-deny" @click="deny" :disabled="loading">✕ Deny</button>
      <button class="btn-always" @click="grant" :disabled="loading">✓ Always Allow</button>
    </div>
  </div>
</template>

<style scoped>
.approval-card {
  border: 1px solid #fff3e0;
  border-radius: 8px;
  margin: 8px 0;
  background: #fffaf0;
  overflow: hidden;
}
.approval-header {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 12px;
  background: #fff8e1;
  border-bottom: 1px solid #fff3e0;
}
.shield-icon { font-size: 16px; }
.approval-title { font-size: 13px; font-weight: 600; color: #e65100; }
.approval-body { padding: 8px 12px; }
.field { font-size: 12px; color: #555; margin-bottom: 4px; }
.field-label { font-weight: 600; color: #333; }
.field code { background: #f5f5f7; padding: 1px 4px; border-radius: 3px; font-size: 11px; }
.approval-actions {
  display: flex;
  gap: 8px;
  padding: 8px 12px;
  border-top: 1px solid #fff3e0;
}
.approval-actions button {
  padding: 6px 14px;
  border: none;
  border-radius: 6px;
  cursor: pointer;
  font-size: 12px;
  font-weight: 500;
}
.btn-approve { background: #e8f5e9; color: #2e7d32; }
.btn-deny { background: #fce4ec; color: #c62828; }
.btn-always { background: #e3f2fd; color: #1565c0; margin-left: auto; }
button:disabled { opacity: 0.5; cursor: default; }
</style>
