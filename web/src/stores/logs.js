import { defineStore } from 'pinia'
import { ref, watch } from 'vue'
import { useProjectsStore } from './projects'

const BASE = import.meta.env.VITE_API_BASE || ''

export const useLogsStore = defineStore('logs', () => {
  const entries = ref([])
  const loading = ref(false)
  const hasMore = ref(false)
  const cursor = ref(0)
  const liveMode = ref(true)

  const filters = ref({
    q: '',
    level: '',
    service: '',
    from: '',
    to: '',
  })

  let ws = null
  let reconnectTimer = null

  async function fetchLogs(append = false) {
    const projects = useProjectsStore()
    if (!projects.activeId) return

    loading.value = true
    const params = new URLSearchParams()
    params.set('project_id', projects.activeId)
    params.set('limit', '100')
    if (filters.value.q) params.set('q', filters.value.q)
    if (filters.value.level) params.set('level', filters.value.level)
    if (filters.value.service) params.set('service', filters.value.service)
    if (filters.value.from) params.set('from', filters.value.from)
    if (filters.value.to) params.set('to', filters.value.to)
    if (append && cursor.value) params.set('cursor', String(cursor.value))

    try {
      const res = await fetch(`${BASE}/api/v1/logs?${params}`)
      const data = await res.json()
      if (append) {
        entries.value = [...entries.value, ...data.logs]
      } else {
        entries.value = data.logs
      }
      hasMore.value = data.has_more
      if (data.logs.length > 0) {
        cursor.value = data.cursor
      }
    } finally {
      loading.value = false
    }
  }

  function connectWebSocket() {
    const projects = useProjectsStore()
    if (!projects.activeId || !projects.token) return

    disconnectWebSocket()

    const protocol = location.protocol === 'https:' ? 'wss:' : 'ws:'
    const host = location.host
    const wsBase = import.meta.env.VITE_WS_BASE || `${protocol}//${host}`
    const url = `${wsBase}/api/v1/logs/stream?project_id=${projects.activeId}&token=${projects.token}`

    ws = new WebSocket(url)
    ws.onmessage = (event) => {
      try {
        const msg = JSON.parse(event.data)
        if (msg.type === 'log' && msg.data) {
          entries.value.unshift(msg.data)
          if (entries.value.length > 500) entries.value.pop()
        }
      } catch {}
    }
    ws.onclose = () => {
      if (liveMode.value) {
        reconnectTimer = setTimeout(connectWebSocket, 2000)
      }
    }
    ws.onerror = () => ws?.close()
  }

  function disconnectWebSocket() {
    clearTimeout(reconnectTimer)
    if (ws) {
      ws.onclose = null
      ws.close()
      ws = null
    }
  }

  function setLiveMode(live) {
    liveMode.value = live
    if (live) {
      connectWebSocket()
    } else {
      disconnectWebSocket()
    }
  }

  return { entries, loading, hasMore, cursor, liveMode, filters, fetchLogs, connectWebSocket, disconnectWebSocket, setLiveMode }
})
