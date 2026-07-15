// API client for Go backend
const BASE_URL = 'http://localhost:8000'

async function request<T>(method: string, path: string, body?: any, signal?: AbortSignal): Promise<T> {
  const opts: RequestInit = {
    method,
    headers: { 'Content-Type': 'application/json' },
    signal,
  }
  if (body) opts.body = JSON.stringify(body)
  const res = await fetch(`${BASE_URL}${path}`, opts)
  if (!res.ok) {
    const err = await res.json().catch(() => ({ error: res.statusText }))
    throw new Error(err.error || res.statusText)
  }
  return res.json()
}

export const api = {
  // Health
  health: () => request<any>('GET', '/api/health'),

  // Chat
  sendMessage: (sessionId: string, message: string) =>
    request<any>('POST', '/api/chat', { session_id: sessionId, message }),
  abort: () => request<any>('POST', '/api/abort'),
  isBusy: () => request<any>('GET', '/api/busy'),

  // Sessions
  getSessions: () => request<any>('GET', '/api/sessions'),
  createSession: (name?: string) => request<any>('POST', '/api/sessions', { name }),
  getSession: (id: string) => request<any>('GET', `/api/sessions/${id}`),
  deleteSession: (id: string) => request<any>('DELETE', `/api/sessions/${id}`),
  updateSession: (id: string, name: string) => request<any>('PUT', `/api/sessions/${id}`, { name }),

  // Messages
  getMessages: (sessionId: string) => request<any>('GET', `/api/sessions/${sessionId}/messages`),

  // Config
  getConfig: () => request<any>('GET', '/api/config'),
  saveAPIKey: (provider: string, key: string) =>
    request<any>('POST', '/api/config/apikey', { provider, key }),
  saveModelPreset: (preset: string) =>
    request<any>('POST', '/api/config/model', { preset }),

  // MCP
  listMCPTools: () => request<any>('GET', '/api/mcp/tools'),
  callMCPTool: (tool: string, args: any) =>
    request<any>('POST', '/api/mcp/call', { tool, args }),

  // Module
  moduleDiscover: (projectDir: string, lazy: boolean) =>
    request<any>('POST', '/api/module/discover', { project_dir: projectDir, lazy }),

  // Project
  getProjectInfo: () => request<any>('GET', '/api/project'),

  // Permission
  grantPermission: (req: any) => request<any>('POST', '/api/permission/grant', req),
  denyPermission: (req: any) => request<any>('POST', '/api/permission/deny', req),
  autoApproveSession: (sessionId: string) =>
    request<any>('POST', '/api/permission/auto-approve', { session_id: sessionId }),
}
