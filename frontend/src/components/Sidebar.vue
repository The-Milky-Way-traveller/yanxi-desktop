<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useSessionStore } from '../stores/session'
import { icon } from './icons'

const store = useSessionStore()
const search = ref('')

const emit = defineEmits<{
  (e: 'showSettings'): void
  (e: 'showGraph'): void
}>()

const filtered = () => {
  if (!search.value) return store.sessions
  const q = search.value.toLowerCase()
  return store.sessions.filter(s => s.name.toLowerCase().includes(q))
}

onMounted(() => {
  store.loadSessions()
})
</script>

<template>
  <aside class="sidebar">
    <div class="sidebar-header">
      <button class="new-chat-btn" @click="store.createSession()" v-html="icon('plus')" title="New Chat" />
      <button class="icon-btn" @click="emit('showGraph')" v-html="icon('graph')" title="Dependency Graph" />
      <button class="icon-btn" @click="emit('showSettings')" v-html="icon('settings')" title="Settings" />
    </div>

    <div class="search-bar">
      <span class="search-icon" v-html="icon('search')" />
      <input v-model="search" placeholder="Search sessions..." />
    </div>

    <div class="session-list">
      <div
        v-for="s in filtered()"
        :key="s.id"
        :class="['session-item', { active: s.id === store.currentSessionId }]"
        @click="store.selectSession(s.id)"
      >
        <span class="session-name">{{ s.name || 'New Chat' }}</span>
        <button
          class="delete-btn"
          @click.stop="store.deleteSession(s.id)"
          v-html="icon('trash')"
          title="Delete"
        />
      </div>
    </div>
  </aside>
</template>

<style scoped>
.sidebar {
  width: 240px;
  background: #fff;
  border-right: 1px solid #e0e0e0;
  display: flex;
  flex-direction: column;
}
.sidebar-header {
  display: flex;
  gap: 4px;
  padding: 12px;
  border-bottom: 1px solid #e0e0e0;
}
.new-chat-btn, .icon-btn {
  width: 32px;
  height: 32px;
  border: none;
  border-radius: 6px;
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  color: #555;
  background: transparent;
}
.new-chat-btn:hover, .icon-btn:hover { background: #f0f0f0; }
.new-chat-btn :deep(svg), .icon-btn :deep(svg) { width: 18px; height: 18px; }
.search-bar {
  display: flex;
  align-items: center;
  padding: 8px 12px;
  gap: 6px;
}
.search-icon :deep(svg) { width: 14px; height: 14px; color: #999; }
.search-bar input {
  flex: 1;
  border: none;
  outline: none;
  font-size: 13px;
  color: #333;
}
.search-bar input::placeholder { color: #bbb; }
.session-list {
  flex: 1;
  overflow-y: auto;
  padding: 4px 8px;
}
.session-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 8px 10px;
  border-radius: 6px;
  cursor: pointer;
  margin-bottom: 2px;
}
.session-item:hover { background: #f5f5f7; }
.session-item.active { background: #007aff10; }
.session-name {
  font-size: 13px;
  color: #333;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  flex: 1;
}
.delete-btn {
  opacity: 0;
  width: 24px;
  height: 24px;
  border: none;
  background: transparent;
  cursor: pointer;
  color: #999;
  display: flex;
  align-items: center;
  justify-content: center;
}
.session-item:hover .delete-btn { opacity: 1; }
.delete-btn :deep(svg) { width: 14px; height: 14px; }
</style>
