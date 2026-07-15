<script setup lang="ts">
import { onMounted } from 'vue'
import { useSessionStore } from '../stores/session'
import { useThemeStore } from '../stores/theme'
import { icon } from './icons'

const store = useSessionStore()
const theme = useThemeStore()

const emit = defineEmits<{
  (e: 'showSettings'): void
}>()

onMounted(() => {
  store.loadProjectInfo()
})
</script>

<template>
  <header class="topbar">
    <div class="brand">
      <span class="logo">✦</span>
      <span class="name">yanxipro</span>
    </div>
    <div class="project-path" :title="store.projectDir">
      {{ store.projectDir || 'No project' }}
    </div>
    <div class="topbar-right">
      <span :class="['mcp-status', store.mcpStatus]">
        {{ store.mcpStatus === 'connected' ? 'MCP ✓' : 'MCP ✗' }}
      </span>
      <button class="theme-btn" @click="theme.toggle()" v-html="icon(theme.dark ? 'sun' : 'moon')" />
      <button class="icon-btn" @click="emit('showSettings')" v-html="icon('settings')" />
    </div>
  </header>
</template>

<style scoped>
.topbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 8px 16px;
  background: #fff;
  border-bottom: 1px solid #e0e0e0;
  height: 44px;
}
.brand { display: flex; align-items: center; gap: 6px; }
.logo { font-size: 18px; color: #007aff; }
.name { font-size: 15px; font-weight: 600; color: #333; }
.project-path {
  font-size: 12px;
  color: #999;
  max-width: 300px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.topbar-right { display: flex; align-items: center; gap: 6px; }
.mcp-status {
  font-size: 11px;
  padding: 2px 8px;
  border-radius: 10px;
}
.mcp-status.connected { background: #e8f5e9; color: #2e7d32; }
.mcp-status.disconnected { background: #fce4ec; color: #c62828; }
.theme-btn, .icon-btn {
  width: 28px; height: 28px;
  border: none; border-radius: 6px;
  cursor: pointer;
  display: flex; align-items: center; justify-content: center;
  color: #555; background: transparent;
}
.theme-btn:hover, .icon-btn:hover { background: #f0f0f0; }
.theme-btn :deep(svg), .icon-btn :deep(svg) { width: 16px; height: 16px; }
</style>
