<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useSessionStore } from '../stores/session'
import { icon } from './icons'
import { api } from '../api/client'

const store = useSessionStore()
const text = ref('')
const textarea = ref<HTMLTextAreaElement>()

function autoResize() {
  const el = textarea.value
  if (el) {
    el.style.height = 'auto'
    el.style.height = Math.min(el.scrollHeight, 200) + 'px'
  }
}

async function send() {
  const msg = text.value.trim()
  if (!msg || store.busy) return
  text.value = ''
  if (textarea.value) {
    textarea.value.style.height = 'auto'
  }
  await store.sendMessage(msg)
}

onMounted(() => {
  // Focus textarea
  textarea.value?.focus()
})
</script>

<template>
  <div class="composer">
    <div class="input-wrapper">
      <textarea
        ref="textarea"
        v-model="text"
        placeholder="Type a message... (Enter to send, Shift+Enter for new line)"
        @keydown.enter.exact.prevent="send"
        @input="autoResize"
        :disabled="store.busy"
        rows="1"
      />
      <button
        v-if="store.busy"
        class="btn-stop"
        @click="api.abort()"
        title="Abort"
        v-html="icon('stop')"
      />
      <button
        v-else
        class="btn-send"
        @click="send"
        :disabled="!text.trim()"
        title="Send"
        v-html="icon('send')"
      />
    </div>
  </div>
</template>

<style scoped>
.composer {
  padding: 12px 16px;
  border-top: 1px solid #e0e0e0;
  background: #fff;
}
.input-wrapper {
  display: flex;
  gap: 8px;
  align-items: flex-end;
}
textarea {
  flex: 1;
  padding: 10px 14px;
  border: 1px solid #d0d0d0;
  border-radius: 8px;
  font-family: inherit;
  font-size: 14px;
  line-height: 1.5;
  resize: none;
  outline: none;
  max-height: 200px;
}
textarea:focus {
  border-color: #007aff;
}
.btn-send, .btn-stop {
  width: 36px;
  height: 36px;
  border: none;
  border-radius: 8px;
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  color: #fff;
  background: #007aff;
  flex-shrink: 0;
}
.btn-send:disabled {
  opacity: 0.4;
  cursor: default;
}
.btn-stop {
  background: #ff3b30;
}
.btn-send :deep(svg), .btn-stop :deep(svg) {
  width: 18px;
  height: 18px;
}
</style>
