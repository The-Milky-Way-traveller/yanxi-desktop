<script setup lang="ts">
import { computed } from 'vue'
import { useSessionStore } from '../stores/session'

const store = useSessionStore()

const msgs = computed(() => store.currentMessages)
</script>

<template>
  <div class="thread">
    <div v-if="msgs.length === 0" class="empty">
      <h2>yanxipro</h2>
      <p>AI-powered coding assistant</p>
      <div class="actions">
        <button class="action-btn" @click="store.createSession()">
          New Chat
        </button>
      </div>
    </div>

    <div v-for="msg in msgs" :key="msg.id" :class="['message', msg.role]">
      <div class="avatar">{{ msg.role === 'user' ? '👤' : '🤖' }}</div>
      <div class="bubble">
        <div class="role-label">{{ msg.role === 'user' ? 'You' : 'Assistant' }}</div>
        <div class="content">{{ msg.content }}</div>
      </div>
    </div>

    <div v-if="store.busy" class="typing">
      <span class="dot">.</span><span class="dot">.</span><span class="dot">.</span>
    </div>

    <div v-if="store.error" class="error">
      ⚠️ {{ store.error }}
    </div>
  </div>
</template>

<style scoped>
.thread {
  flex: 1;
  padding: 20px;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  gap: 16px;
}
.empty {
  text-align: center;
  padding: 80px 20px;
  color: #999;
}
.empty h2 { font-size: 24px; color: #333; margin-bottom: 8px; }
.actions { margin-top: 20px; }
.action-btn {
  padding: 8px 20px;
  border: 1px solid #007aff;
  border-radius: 8px;
  background: transparent;
  color: #007aff;
  cursor: pointer;
  font-size: 14px;
}
.action-btn:hover { background: #007aff10; }
.message { display: flex; gap: 12px; }
.avatar { font-size: 24px; line-height: 1; }
.bubble {
  flex: 1;
  background: #fff;
  border-radius: 12px;
  padding: 12px 16px;
  box-shadow: 0 1px 3px rgba(0,0,0,0.08);
}
.message.user .bubble { background: #007aff08; }
.role-label { font-size: 12px; font-weight: 600; color: #666; margin-bottom: 4px; }
.content { font-size: 14px; line-height: 1.6; white-space: pre-wrap; }
.typing { padding: 12px 16px; color: #999; font-size: 24px; }
.dot { animation: blink 1.4s infinite; }
.dot:nth-child(2) { animation-delay: 0.2s; }
.dot:nth-child(3) { animation-delay: 0.4s; }
@keyframes blink { 0%, 100% { opacity: 0.2; } 50% { opacity: 1; } }
.error { padding: 10px 16px; background: #fff0f0; border-radius: 8px; color: #d32f2f; font-size: 13px; }
</style>
