import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { api } from '../api/client'

export interface Message {
  id: string
  session_id: string
  role: string
  content: string
  created_at?: string
  segments?: MessageSegment[]
}

export interface MessageSegment {
  type: 'text' | 'reasoning' | 'tool_use' | 'tool_result'
  content: string
  tool_name?: string
  tool_input?: string
  tool_result?: string
  is_error?: boolean
}

export interface Session {
  id: string
  name: string
  created_at?: string
  updated_at?: string
}

export const useSessionStore = defineStore('session', () => {
  const messages = ref<Message[]>([])
  const sessions = ref<Session[]>([])
  const currentSessionId = ref<string | null>(null)
  const busy = ref(false)
  const error = ref<string | null>(null)
  const mcpStatus = ref('disconnected')
  const projectDir = ref('')

  const currentSession = computed(() =>
    sessions.value.find(s => s.id === currentSessionId.value) || null
  )

  const currentMessages = computed(() =>
    messages.value.filter(m => m.session_id === currentSessionId.value)
  )

  async function loadSessions() {
    try {
      const data = await api.getSessions() as any
      sessions.value = data.sessions || []
    } catch (e: any) {
      error.value = `Failed to load sessions: ${e.message}`
    }
  }

  async function createSession(name?: string) {
    const data = await api.createSession(name) as any
    if (data?.session) {
      sessions.value.unshift(data.session)
      await selectSession(data.session.id)
    }
  }

  async function selectSession(id: string) {
    currentSessionId.value = id
    await loadMessages(id)
  }

  async function loadMessages(sessionId: string) {
    try {
      const data = await api.getSession(sessionId) as any
      messages.value = data.messages || []
    } catch (e: any) {
      error.value = `Failed to load messages: ${e.message}`
    }
  }

  async function deleteSession(id: string) {
    await api.deleteSession(id)
    sessions.value = sessions.value.filter(s => s.id !== id)
    if (currentSessionId.value === id) {
      currentSessionId.value = null
      messages.value = []
    }
  }

  async function sendMessage(content: string) {
    if (!currentSessionId.value) {
      await createSession()
    }
    const sid = currentSessionId.value!
    busy.value = true
    error.value = null

    // Add user message optimistically
    const tempId = `temp-${Date.now()}`
    messages.value.push({
      id: tempId,
      session_id: sid,
      role: 'user',
      content,
    })

    try {
      const data = await api.sendMessage(sid, content) as any
      // Replace temp message with real one
      const idx = messages.value.findIndex(m => m.id === tempId)
      if (idx >= 0) {
        messages.value[idx] = { ...messages.value[idx], id: data.user_msg?.id || tempId }
      }
      // Add assistant reply
      if (data.reply) {
        messages.value.push({
          id: `reply-${Date.now()}`,
          session_id: sid,
          role: 'assistant',
          content: data.reply,
        })
      }
      // Refresh sessions to get updated title
      await loadSessions()
    } catch (e: any) {
      error.value = `Send failed: ${e.message}`
    } finally {
      busy.value = false
    }
  }

  function addMessage(msg: Message) {
    messages.value.push(msg)
  }

  function clearMessages() {
    messages.value = []
  }

  async function loadProjectInfo() {
    try {
      const data = await api.getProjectInfo() as any
      mcpStatus.value = data.mcp_status || 'disconnected'
      projectDir.value = data.project_dir || ''
    } catch {}
  }

  return {
    messages, sessions, currentSessionId, busy, error,
    mcpStatus, projectDir, currentSession, currentMessages,
    loadSessions, createSession, selectSession, loadMessages,
    deleteSession, sendMessage, addMessage, clearMessages, loadProjectInfo,
  }
})
