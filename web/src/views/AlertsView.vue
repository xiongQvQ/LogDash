<script setup>
import { ref, onMounted } from 'vue'
import { useProjectsStore } from '../stores/projects'

const projects = useProjectsStore()
const alerts = ref([])
const showCreate = ref(false)
const form = ref({ name: '', channel_type: 'slack', channel_config: '', level_filter: 'ERROR,FATAL', threshold_count: 3, threshold_window_seconds: 300, cooldown_seconds: 300, query: '' })
const saving = ref(false)

async function fetchAlerts() {
  if (!projects.activeId) return
  const res = await fetch(`/api/v1/alerts?project_id=${projects.activeId}`)
  alerts.value = await res.json()
}

async function create() {
  saving.value = true
  try {
    const token = localStorage.getItem('adminToken') || ''
    await fetch('/api/v1/alerts', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', 'Authorization': `Bearer ${token}` },
      body: JSON.stringify({ ...form.value, project_id: projects.activeId, enabled: true }),
    })
    showCreate.value = false
    fetchAlerts()
  } finally { saving.value = false }
}

async function toggle(alert) {
  const token = localStorage.getItem('adminToken') || ''
  await fetch(`/api/v1/alerts/${alert.id}`, {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json', 'Authorization': `Bearer ${token}` },
    body: JSON.stringify({ enabled: !alert.enabled }),
  })
  fetchAlerts()
}

async function remove(id) {
  const token = localStorage.getItem('adminToken') || ''
  await fetch(`/api/v1/alerts/${id}`, { method: 'DELETE', headers: { 'Authorization': `Bearer ${token}` } })
  fetchAlerts()
}

onMounted(fetchAlerts)

const channels = [
  { value: 'slack', label: 'Slack', desc: 'Webhook URL', placeholder: 'https://hooks.slack.com/services/...' },
  { value: 'discord', label: 'Discord', desc: 'Webhook URL', placeholder: 'https://discord.com/api/webhooks/...' },
  { value: 'webhook', label: 'Generic Webhook', desc: 'POST URL', placeholder: 'https://example.com/webhook' },
]
</script>

<template>
  <div>
    <div class="flex items-center justify-between mb-6">
      <h1 class="text-2xl font-bold" style="color: var(--text-primary)">Alerts</h1>
      <button @click="showCreate = !showCreate" class="px-4 py-2 rounded-lg text-sm font-medium" style="background-color: #3b82f6; color: white">
        New Alert
      </button>
    </div>

    <div v-if="!projects.activeId" class="text-center py-16" style="color: var(--text-secondary)">Select a project to manage alerts.</div>

    <template v-else>
      <!-- Create form -->
      <div v-if="showCreate" class="mb-6 p-4 rounded-lg border space-y-3" style="background-color: var(--bg-secondary); border-color: var(--border-color)">
        <input v-model="form.name" placeholder="Alert name (e.g. Production Errors)" class="w-full px-3 py-2 rounded-lg text-sm border" :style="{ backgroundColor: 'var(--bg-primary)', color: 'var(--text-primary)', borderColor: 'var(--border-color)' }" />
        <div class="grid grid-cols-3 gap-3">
          <select v-model="form.channel_type" class="px-3 py-2 rounded-lg text-sm border" :style="{ backgroundColor: 'var(--bg-primary)', color: 'var(--text-primary)', borderColor: 'var(--border-color)' }">
            <option v-for="ch in channels" :key="ch.value" :value="ch.value">{{ ch.label }}</option>
          </select>
          <input v-model="form.channel_config" :placeholder="channels.find(c=>c.value===form.channel_type)?.placeholder" class="col-span-2 px-3 py-2 rounded-lg text-sm border font-mono" :style="{ backgroundColor: 'var(--bg-primary)', color: 'var(--text-primary)', borderColor: 'var(--border-color)' }" />
        </div>
        <div class="grid grid-cols-5 gap-3 text-sm">
          <div>
            <label class="block text-xs mb-1" style="color: var(--text-secondary)">Level Filter</label>
            <input v-model="form.level_filter" class="w-full px-2 py-2 rounded-lg border" :style="{ backgroundColor: 'var(--bg-primary)', color: 'var(--text-primary)', borderColor: 'var(--border-color)' }" />
          </div>
          <div>
            <label class="block text-xs mb-1" style="color: var(--text-secondary)">Threshold</label>
            <input v-model.number="form.threshold_count" type="number" min="1" class="w-full px-2 py-2 rounded-lg border" :style="{ backgroundColor: 'var(--bg-primary)', color: 'var(--text-primary)', borderColor: 'var(--border-color)' }" />
          </div>
          <div>
            <label class="block text-xs mb-1" style="color: var(--text-secondary)">Window (s)</label>
            <input v-model.number="form.threshold_window_seconds" type="number" class="w-full px-2 py-2 rounded-lg border" :style="{ backgroundColor: 'var(--bg-primary)', color: 'var(--text-primary)', borderColor: 'var(--border-color)' }" />
          </div>
          <div>
            <label class="block text-xs mb-1" style="color: var(--text-secondary)">Cooldown (s)</label>
            <input v-model.number="form.cooldown_seconds" type="number" class="w-full px-2 py-2 rounded-lg border" :style="{ backgroundColor: 'var(--bg-primary)', color: 'var(--text-primary)', borderColor: 'var(--border-color)' }" />
          </div>
          <div>
            <label class="block text-xs mb-1" style="color: var(--text-secondary)">Query</label>
            <input v-model="form.query" placeholder="optional" class="w-full px-2 py-2 rounded-lg border" :style="{ backgroundColor: 'var(--bg-primary)', color: 'var(--text-primary)', borderColor: 'var(--border-color)' }" />
          </div>
        </div>
        <div class="flex gap-2">
          <button @click="create" :disabled="saving || !form.name || !form.channel_config" class="px-4 py-2 rounded-lg text-sm font-medium" style="background-color: #3b82f6; color: white">{{ saving ? 'Saving...' : 'Create' }}</button>
          <button @click="showCreate = false" class="px-4 py-2 rounded-lg text-sm" style="background-color: var(--bg-tertiary); color: var(--text-primary)">Cancel</button>
        </div>
      </div>

      <!-- Alert list -->
      <div v-if="alerts.length" class="space-y-3">
        <div v-for="a in alerts" :key="a.id" class="p-4 rounded-lg border flex items-center justify-between" style="background-color: var(--bg-secondary); border-color: var(--border-color)">
          <div class="flex-1 min-w-0">
            <div class="flex items-center gap-2">
              <span class="font-semibold text-sm" style="color: var(--text-primary)">{{ a.name }}</span>
              <span class="text-xs px-1.5 py-0.5 rounded font-mono" :style="{ backgroundColor: a.channel_type === 'slack' ? '#fef3c7' : a.channel_type === 'discord' ? '#e0e7ff' : '#d1fae5', color: a.channel_type === 'slack' ? '#92400e' : a.channel_type === 'discord' ? '#3730a3' : '#065f46' }">{{ a.channel_type }}</span>
              <span v-if="a.enabled" class="text-xs px-1.5 py-0.5 rounded" style="background-color: #d1fae5; color: #065f46">active</span>
              <span v-else class="text-xs px-1.5 py-0.5 rounded" style="background-color: #e5e7eb; color: #6b7280">paused</span>
            </div>
            <div class="text-xs mt-1" style="color: var(--text-secondary)">
              {{ a.level_filter }} · threshold: {{ a.threshold_count }} in {{ a.threshold_window_seconds }}s · cooldown: {{ a.cooldown_seconds }}s
              <span v-if="a.last_fired_at"> · last fired: {{ new Date(a.last_fired_at).toLocaleString() }}</span>
            </div>
          </div>
          <div class="flex items-center gap-2">
            <button @click="toggle(a)" class="px-3 py-1.5 rounded text-xs font-medium" :style="a.enabled ? { backgroundColor: 'var(--bg-tertiary)', color: 'var(--text-primary)' } : { backgroundColor: '#d1fae5', color: '#065f46' }">
              {{ a.enabled ? 'Pause' : 'Resume' }}
            </button>
            <button @click="remove(a.id)" class="px-3 py-1.5 rounded text-xs font-medium" style="color: #ef4444">Delete</button>
          </div>
        </div>
      </div>

      <div v-else class="text-center py-16" style="color: var(--text-secondary)">
        <div class="text-4xl mb-4">🔔</div>
        <p class="text-lg font-medium mb-2" style="color: var(--text-primary)">No alerts configured</p>
        <p>Create an alert to get notified when errors spike — set up Slack, Discord, or webhook notifications.</p>
      </div>
    </template>
  </div>
</template>
