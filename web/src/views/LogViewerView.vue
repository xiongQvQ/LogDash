<script setup>
import { onMounted } from 'vue'
import { useProjectsStore } from '../stores/projects'
import { useLogsStore } from '../stores/logs'
import FilterBar from '../components/filters/FilterBar.vue'
import LogTable from '../components/logs/LogTable.vue'

const projects = useProjectsStore()
const logs = useLogsStore()

onMounted(() => {
  if (projects.activeId) {
    logs.fetchLogs()
    logs.connectWebSocket()
  }
})
</script>

<template>
  <div>
    <h1 class="text-2xl font-bold mb-6" style="color: var(--text-primary)">Logs</h1>

    <div v-if="!projects.activeId" class="text-center py-16" style="color: var(--text-secondary)">
      <p>Select a project to view logs.</p>
    </div>

    <template v-else>
      <FilterBar />
      <LogTable />
    </template>
  </div>
</template>
