<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { api } from '../api/client'

interface ModuleNode {
  name: string
  deps: string[]
  dependents: string[]
  language: string
  description: string
}

const modules = ref<ModuleNode[]>([])
const error = ref('')

onMounted(async () => {
  try {
    const data = await api.moduleDiscover('.', true) as any
    if (data?.project?.modules) {
      modules.value = data.project.modules.map((m: any) => ({
        name: m.name,
        deps: m.dependencies || [],
        dependents: m.dependents || [],
        language: m.language,
        description: m.description || '',
      }))
    }
  } catch (e: any) {
    error.value = e.message
  }
})
</script>

<template>
  <div class="dep-graph">
    <h3>Module Dependency Graph</h3>
    <div v-if="error" class="error">⚠️ {{ error }}</div>
    <div v-if="modules.length === 0 && !error" class="loading">Loading modules...</div>
    <div class="module-list">
      <div v-for="mod in modules" :key="mod.name" class="module-card">
        <div class="module-header">
          <span class="module-name">{{ mod.name }}</span>
          <span class="module-lang">{{ mod.language }}</span>
        </div>
        <div class="module-desc">{{ mod.description || 'No description' }}</div>
        <div class="module-deps" v-if="mod.deps.length > 0">
          <span class="label">Depends on:</span>
          <span v-for="d in mod.deps" :key="d" class="dep-tag">{{ d }}</span>
        </div>
        <div class="module-deps" v-if="mod.dependents.length > 0">
          <span class="label">Used by:</span>
          <span v-for="d in mod.dependents" :key="d" class="dep-tag dependent">{{ d }}</span>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.dep-graph { padding: 16px; }
h3 { font-size: 14px; font-weight: 600; margin-bottom: 12px; }
.loading, .error { font-size: 13px; color: #999; }
.error { color: #d32f2f; }
.module-list { display: flex; flex-direction: column; gap: 8px; }
.module-card {
  padding: 12px;
  border: 1px solid #e0e0e0;
  border-radius: 8px;
  background: #fafafa;
}
.module-header {
  display: flex; align-items: center; gap: 8px; margin-bottom: 4px;
}
.module-name { font-weight: 600; font-size: 14px; color: #333; }
.module-lang {
  font-size: 11px;
  padding: 1px 6px;
  border-radius: 10px;
  background: #e3f2fd;
  color: #1565c0;
}
.module-desc { font-size: 12px; color: #666; margin-bottom: 6px; }
.module-deps { display: flex; flex-wrap: wrap; gap: 4px; align-items: center; margin-top: 4px; }
.label { font-size: 11px; color: #999; }
.dep-tag {
  font-size: 11px;
  padding: 1px 6px;
  border-radius: 10px;
  background: #f3e5f5;
  color: #7b1fa2;
}
.dep-tag.dependent { background: #e8f5e9; color: #2e7d32; }
</style>
