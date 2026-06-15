<script setup>
import { ref, onMounted, watch, nextTick } from 'vue'
import { useProjectsStore } from '../stores/projects'
import { useLogsStore } from '../stores/logs'
import OnboardingWizard from './OnboardingWizard.vue'

const projects = useProjectsStore()
const logs = useLogsStore()
const stats = ref(null)
const recentErrors = ref([])
const timeSeries = ref([])
const loading = ref(false)
const chartCanvas = ref(null)

async function fetchData() {
  if (!projects.activeId) return
  loading.value = true
  try {
    const [statsRes, logsRes, tsRes] = await Promise.all([
      fetch(`/api/v1/stats?project_id=${projects.activeId}`),
      fetch(`/api/v1/logs?project_id=${projects.activeId}&level=ERROR,FATAL&limit=10`),
      fetch(`/api/v1/timeseries?project_id=${projects.activeId}`)
    ])
    stats.value = await statsRes.json()
    const logData = await logsRes.json()
    recentErrors.value = logData.logs || []
    timeSeries.value = await tsRes.json()
    await nextTick()
    drawChart()
  } finally {
    loading.value = false
  }
}

function drawChart() {
  if (!chartCanvas.value || !timeSeries.value.length) return
  const canvas = chartCanvas.value
  const ctx = canvas.getContext('2d')
  const W = canvas.width = canvas.offsetWidth * 2
  const H = canvas.height = canvas.offsetHeight * 2
  ctx.scale(2, 2)

  const data = timeSeries.value
  const maxVal = Math.max(1, ...data.map(d => d.total))
  const barW = Math.max(4, canvas.offsetWidth / data.length - 2)

  data.forEach((d, i) => {
    const x = i * (barW + 2)
    const h = (d.total / maxVal) * (canvas.offsetHeight - 20)
    ctx.fillStyle = 'var(--bg-tertiary)'
    ctx.fillRect(x, canvas.offsetHeight - h - 10, barW, h)
    if (d.levels?.ERROR) {
      const eh = (d.levels.ERROR / maxVal) * (canvas.offsetHeight - 20)
      ctx.fillStyle = '#ef4444'
      ctx.fillRect(x, canvas.offsetHeight - eh - 10, barW, eh)
    }
  })
}

watch(() => projects.activeId, fetchData)
watch(() => projects.list.length, fetchData)
onMounted(fetchData)

function timeAgo(ts) {
  const diff = Date.now() - new Date(ts).getTime()
  if (diff < 60000) return Math.floor(diff / 1000) + 's ago'
  if (diff < 3600000) return Math.floor(diff / 60000) + 'm ago'
  return Math.floor(diff / 3600000) + 'h ago'
}
</script>

<template>
  <div>
    <!-- Onboarding: no projects at all -->
    <OnboardingWizard v-if="!projects.loading && projects.list.length === 0" />

    <!-- Projects exist but none selected -->
    <div v-else-if="!projects.activeId" class="text-center py-16" style="color: var(--text-secondary)">
      <div class="text-4xl mb-4">👆</div>
      <p class="text-lg font-medium mb-2" style="color: var(--text-primary)">Select a project</p>
      <p>Choose a project from the sidebar or <router-link to="/projects" style="color: #3b82f6">create a new one</router-link>.</p>
    </div>

    <!-- Dashboard -->
    <template v-else>
      <h1 class="text-2xl font-bold mb-6" style="color: var(--text-primary)">Dashboard</h1>

      <div v-if="loading" class="text-center py-8" style="color: var(--text-secondary)">Loading...</div>

      <template v-else-if="stats">
        <!-- Stats cards -->
        <div class="grid grid-cols-4 gap-4 mb-6">
          <div class="p-4 rounded-lg border" style="background-color: var(--bg-secondary); border-color: var(--border-color)">
            <div class="text-xs font-semibold uppercase mb-1" style="color: var(--text-secondary)">Total Logs</div>
            <div class="text-2xl font-bold" style="color: var(--text-primary)">{{ stats.total_logs?.toLocaleString() }}</div>
          </div>
          <div class="p-4 rounded-lg border" style="background-color: var(--bg-secondary); border-color: var(--border-color)">
            <div class="text-xs font-semibold uppercase mb-1" style="color: var(--text-secondary)">Errors</div>
            <div class="text-2xl font-bold" style="color: #ef4444">{{ stats.error_count?.toLocaleString() }}</div>
          </div>
          <div class="p-4 rounded-lg border" style="background-color: var(--bg-secondary); border-color: var(--border-color)">
            <div class="text-xs font-semibold uppercase mb-1" style="color: var(--text-secondary)">Warnings</div>
            <div class="text-2xl font-bold" style="color: #f59e0b">{{ stats.warn_count?.toLocaleString() }}</div>
          </div>
          <div class="p-4 rounded-lg border" style="background-color: var(--bg-secondary); border-color: var(--border-color)">
            <div class="text-xs font-semibold uppercase mb-1" style="color: var(--text-secondary)">Rate (per min)</div>
            <div class="text-2xl font-bold" style="color: var(--text-primary)">{{ stats.log_rate_per_minute?.toFixed(1) || '0' }}</div>
          </div>
        </div>

        <!-- Time-series chart -->
        <div v-if="timeSeries.length" class="mb-6 p-4 rounded-lg border" style="background-color: var(--bg-secondary); border-color: var(--border-color)">
          <h2 class="text-sm font-semibold mb-3 uppercase" style="color: var(--text-secondary)">Activity Over Time</h2>
          <canvas ref="chartCanvas" class="w-full" style="height: 120px"></canvas>
        </div>

        <div class="grid grid-cols-2 gap-6">
          <!-- Level distribution -->
          <div class="p-4 rounded-lg border" style="background-color: var(--bg-secondary); border-color: var(--border-color)">
            <h2 class="text-sm font-semibold mb-4 uppercase" style="color: var(--text-secondary)">Level Distribution</h2>
            <div class="space-y-3">
              <div v-for="lc in stats.level_distribution" :key="lc.level">
                <div class="flex justify-between text-sm mb-1">
                  <span :class="`log-level-${lc.level.toLowerCase()}`" class="font-semibold">{{ lc.level }}</span>
                  <span style="color: var(--text-secondary)">{{ lc.count?.toLocaleString() }}</span>
                </div>
                <div class="h-2 rounded-full" style="background-color: var(--bg-tertiary)">
                  <div class="h-2 rounded-full transition-all" :class="`log-level-${lc.level.toLowerCase()}`"
                    :style="{ width: Math.max((lc.count / (stats.total_logs || 1)) * 100, 2) + '%', backgroundColor: 'currentColor', opacity: 0.5 }" />
                </div>
              </div>
            </div>
          </div>

          <!-- Top services -->
          <div class="p-4 rounded-lg border" style="background-color: var(--bg-secondary); border-color: var(--border-color)">
            <h2 class="text-sm font-semibold mb-4 uppercase" style="color: var(--text-secondary)">Top Services</h2>
            <div v-if="stats.top_services?.length" class="space-y-2">
              <div v-for="(svc, i) in stats.top_services" :key="svc.service" class="flex justify-between items-center text-sm">
                <span class="flex items-center gap-2">
                  <span class="w-5 h-5 rounded text-xs flex items-center justify-center font-bold" style="background-color: var(--bg-tertiary); color: var(--text-secondary)">{{ i + 1 }}</span>
                  {{ svc.service }}
                </span>
                <span style="color: var(--text-secondary)">{{ svc.count?.toLocaleString() }}</span>
              </div>
            </div>
            <div v-else class="text-sm" style="color: var(--text-secondary)">No data</div>
          </div>
        </div>

        <!-- Recent errors -->
        <div v-if="recentErrors.length" class="mt-6 p-4 rounded-lg border" style="background-color: var(--bg-secondary); border-color: var(--border-color)">
          <h2 class="text-sm font-semibold mb-4 uppercase" style="color: var(--text-secondary)">
            Recent Errors &amp; Fatal
            <router-link to="/logs" class="text-xs font-normal ml-2" style="color: #3b82f6">view all →</router-link>
          </h2>
          <div class="space-y-1">
            <div v-for="e in recentErrors" :key="e.id"
              class="flex items-center gap-3 px-3 py-2 rounded text-sm font-mono"
              style="background-color: var(--bg-primary)">
              <span style="color: var(--text-secondary); font-size: 11px">{{ timeAgo(e.timestamp) }}</span>
              <span class="font-semibold uppercase text-xs" style="color: #ef4444">{{ e.level }}</span>
              <span style="color: var(--text-secondary)">{{ e.service }}</span>
              <span class="flex-1 truncate" style="color: var(--text-primary)">{{ e.message }}</span>
            </div>
          </div>
        </div>
      </template>
    </template>
  </div>
</template>
