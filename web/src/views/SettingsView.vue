<script setup>
import { ref, onMounted } from 'vue'
import { useThemeStore } from '../stores/theme'

const theme = useThemeStore()
const adminToken = ref(localStorage.getItem('adminToken') || '')

onMounted(() => {
  if (!adminToken.value) {
    adminToken.value = localStorage.getItem('adminToken') || ''
  }
})

function saveToken() {
  localStorage.setItem('adminToken', adminToken.value)
}
</script>

<template>
  <div>
    <h1 class="text-2xl font-bold mb-6" style="color: var(--text-primary)">Settings</h1>

    <div class="max-w-lg space-y-6">
      <!-- Theme -->
      <div class="p-4 rounded-lg border" style="background-color: var(--bg-secondary); border-color: var(--border-color)">
        <h2 class="text-sm font-semibold mb-3 uppercase" style="color: var(--text-secondary)">Appearance</h2>
        <div class="flex items-center gap-3">
          <button @click="theme.toggle()"
            class="px-4 py-2 rounded-lg text-sm font-medium transition-colors"
            style="background-color: var(--bg-tertiary); color: var(--text-primary)">
            {{ theme.dark ? 'Switch to Light' : 'Switch to Dark' }}
          </button>
          <span class="text-sm" style="color: var(--text-secondary)">Current: {{ theme.dark ? 'Dark' : 'Light' }}</span>
        </div>
      </div>

      <!-- Admin Token -->
      <div class="p-4 rounded-lg border" style="background-color: var(--bg-secondary); border-color: var(--border-color)">
        <h2 class="text-sm font-semibold mb-3 uppercase" style="color: var(--text-secondary)">Admin Token</h2>
        <p class="text-xs mb-3" style="color: var(--text-secondary)">
          Set the admin token to match the LOGWISE_ADMIN_TOKEN environment variable on your server.
        </p>
        <div class="flex gap-2">
          <input v-model="adminToken" type="password"
            class="flex-1 px-3 py-2 rounded-lg text-sm border font-mono"
            :style="{ backgroundColor: 'var(--bg-primary)', color: 'var(--text-primary)', borderColor: 'var(--border-color)' }"
          />
          <button @click="saveToken"
            class="px-4 py-2 rounded-lg text-sm font-medium transition-colors"
            style="background-color: #3b82f6; color: white">
            Save
          </button>
        </div>
      </div>

      <!-- Ingest example -->
      <div class="p-4 rounded-lg border" style="background-color: var(--bg-secondary); border-color: var(--border-color)">
        <h2 class="text-sm font-semibold mb-3 uppercase" style="color: var(--text-secondary)">Ingest Example</h2>
        <p class="text-xs mb-3" style="color: var(--text-secondary)">
          Send logs via HTTP POST. Replace &lt;token&gt; with your project's API key.
        </p>
        <pre class="p-3 rounded-lg text-xs font-mono overflow-x-auto" style="background-color: var(--bg-primary); color: var(--text-primary)">curl -X POST http://localhost:8080/api/v1/ingest \
  -H "Content-Type: application/json" \
  -H "X-Logdash-Token: &lt;token&gt;" \
  -d '{"service":"myapp","level":"INFO","message":"Hello LogWise!"}'</pre>
      </div>

      <!-- Version -->
      <div class="text-xs" style="color: var(--text-secondary)">
        LogWise v1.0.0 — MIT License
      </div>
    </div>
  </div>
</template>
