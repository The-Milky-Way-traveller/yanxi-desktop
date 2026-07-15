<script setup lang="ts">
import { useSessionStore } from '../stores/session'

const store = useSessionStore()
</script>

<template>
  <footer class="statusbar">
    <span class="left">yanxipro v0.1.0</span>
    <span class="center" v-if="store.busy">🔄 Processing...</span>
    <span class="right">MCP: {{ store.mcpStatus }}</span>
  </footer>
</template>

<style scoped>
.statusbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 4px 16px;
  background: #fff;
  border-top: 1px solid #e0e0e0;
  font-size: 11px;
  color: #999;
  height: 28px;
}
.center { color: #007aff; }
</style>
