<script setup>
import { useLogsStore } from '../../stores/logs'

const logs = useLogsStore()

const levels = ['DEBUG', 'INFO', 'WARN', 'ERROR', 'FATAL']

function apply() {
  logs.fetchLogs()
}

function toggleLive() {
  logs.setLiveMode(!logs.liveMode)
}

function clearFilters() {
  logs.filters.q = ''
  logs.filters.level = ''
  logs.filters.service = ''
  logs.filters.from = ''
  logs.filters.to = ''
  apply()
}
</script>

<template>
  <div class="flex flex-wrap items-center gap-3 mb-4">
    <!-- Live toggle -->
    <button @click="toggleLive"
      class="flex items-center gap-2 px-3 py-1.5 rounded-lg text-xs font-semibold transition-colors border"
      :style="logs.liveMode
        ? { backgroundColor: '#dcfce7', color: '#166534', borderColor: '#bbf7d0' }
        : { backgroundColor: 'var(--bg-tertiary)', color: 'var(--text-secondary)', borderColor: 'var(--border-color)' }"
    >
      <span class="w-2 h-2 rounded-full" :class="logs.liveMode ? 'bg-green-500 animate-pulse' : 'bg-gray-400'"></span>
      {{ logs.liveMode ? 'LIVE' : 'PAUSED' }}
    </button>

    <!-- Search -->
    <input v-model="logs.filters.q" @keyup.enter="apply" placeholder="Search logs..."
      class="px-3 py-1.5 rounded-lg text-sm border w-48"
      :style="{ backgroundColor: 'var(--bg-secondary)', color: 'var(--text-primary)', borderColor: 'var(--border-color)' }"
    />

    <!-- Level filter -->
    <select v-model="logs.filters.level" @change="apply"
      class="px-3 py-1.5 rounded-lg text-sm border"
      :style="{ backgroundColor: 'var(--bg-secondary)', color: 'var(--text-primary)', borderColor: 'var(--border-color)' }"
    >
      <option value="">All levels</option>
      <option v-for="l in levels" :key="l" :value="l">{{ l }}</option>
    </select>

    <!-- Service filter -->
    <input v-model="logs.filters.service" @keyup.enter="apply" placeholder="Service..."
      class="px-3 py-1.5 rounded-lg text-sm border w-36"
      :style="{ backgroundColor: 'var(--bg-secondary)', color: 'var(--text-primary)', borderColor: 'var(--border-color)' }"
    />

    <!-- Apply -->
    <button @click="apply"
      class="px-3 py-1.5 rounded-lg text-sm font-medium transition-colors"
      style="background-color: var(--bg-tertiary); color: var(--text-primary)">
      Apply
    </button>

    <button @click="clearFilters"
      class="px-3 py-1.5 rounded-lg text-sm transition-colors"
      style="color: var(--text-secondary)">
      Clear
    </button>
  </div>
</template>
