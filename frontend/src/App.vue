<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useThemeStore } from './stores/theme'

import TopBar from './components/TopBar.vue'
import Sidebar from './components/Sidebar.vue'
import Thread from './components/Thread.vue'
import Composer from './components/Composer.vue'
import ContextPanel from './components/ContextPanel.vue'
import StatusBar from './components/StatusBar.vue'
import SettingsModal from './components/SettingsModal.vue'

const theme = useThemeStore()
const showSettings = ref(false)

onMounted(() => {
  theme.init()
})
</script>

<template>
  <div class="app">
    <TopBar @show-settings="showSettings = true" />
    <div class="main-layout">
      <Sidebar @show-settings="showSettings = true" @show-graph="() => {}" />
      <div class="chat-area">
        <Thread />
        <Composer />
      </div>
      <ContextPanel />
    </div>
    <StatusBar />
    <SettingsModal :visible="showSettings" @close="showSettings = false" />
  </div>
</template>

<style>
* { margin: 0; padding: 0; box-sizing: border-box; }
body {
  font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif;
  background: #f5f5f7;
  color: #1d1d1f;
  -webkit-font-smoothing: antialiased;
}
.app {
  display: flex;
  flex-direction: column;
  height: 100vh;
}
.main-layout {
  display: flex;
  flex: 1;
  overflow: hidden;
}
.chat-area {
  flex: 1;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}
</style>
