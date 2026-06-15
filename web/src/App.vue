<script setup>
import { onMounted } from 'vue'
import { useThemeStore } from './stores/theme'
import { useProjectsStore } from './stores/projects'
import { useLogsStore } from './stores/logs'
import AppShell from './components/layout/AppShell.vue'

const theme = useThemeStore()
const projects = useProjectsStore()
const logs = useLogsStore()

onMounted(async () => {
  await projects.fetchProjects()
  if (projects.activeId) {
    logs.fetchLogs()
    logs.connectWebSocket()
  }
})
</script>

<template>
  <AppShell>
    <router-view />
  </AppShell>
</template>
