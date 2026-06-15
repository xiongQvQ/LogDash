import { defineStore } from 'pinia'
import { ref, computed } from 'vue'

const BASE = import.meta.env.VITE_API_BASE || ''

export const useProjectsStore = defineStore('projects', () => {
  const list = ref([])
  const activeId = ref(localStorage.getItem('activeProjectId') || '')
  const loading = ref(false)

  const active = computed(() => list.value.find(p => p.id === activeId.value) || null)
  const token = computed(() => active.value?.api_key || '')

  async function fetchProjects() {
    loading.value = true
    try {
      const token = localStorage.getItem('adminToken') || ''
      const res = await fetch(`${BASE}/api/v1/projects`, {
        headers: token ? { 'Authorization': `Bearer ${token}` } : {},
      })
      if (!res.ok) { list.value = []; return }
      list.value = await res.json()
    } finally {
      loading.value = false
    }
  }

  async function createProject(name, description) {
    const token = localStorage.getItem('adminToken') || ''
    const res = await fetch(`${BASE}/api/v1/projects`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', 'Authorization': `Bearer ${token}` },
      body: JSON.stringify({ name, description }),
    })
    if (!res.ok) throw new Error((await res.json()).error)
    const project = await res.json()
    list.value.push(project)
    return project
  }

  async function deleteProject(id) {
    const token = localStorage.getItem('adminToken') || ''
    const res = await fetch(`${BASE}/api/v1/projects/${id}`, {
      method: 'DELETE',
      headers: { 'Authorization': `Bearer ${token}` },
    })
    if (!res.ok) throw new Error((await res.json()).error)
    list.value = list.value.filter(p => p.id !== id)
    if (activeId.value === id) {
      activeId.value = ''
      localStorage.removeItem('activeProjectId')
    }
  }

  function setActive(id) {
    activeId.value = id
    localStorage.setItem('activeProjectId', id)
  }

  return { list, activeId, active, token, loading, fetchProjects, createProject, deleteProject, setActive }
})
