<script setup>
import { ref, onMounted } from 'vue'
import { useProjectsStore } from '../stores/projects'

const projects = useProjectsStore()
const showCreate = ref(false)
const newName = ref('')
const newDesc = ref('')
const creating = ref(false)
const error = ref('')
const copiedId = ref('')

onMounted(() => projects.fetchProjects())

async function create() {
  error.value = ''
  creating.value = true
  try {
    await projects.createProject(newName.value, newDesc.value)
    newName.value = ''
    newDesc.value = ''
    showCreate.value = false
  } catch (e) {
    error.value = e.message
  } finally {
    creating.value = false
  }
}

async function copyKey(id, key) {
  await navigator.clipboard.writeText(key)
  copiedId.value = id
  setTimeout(() => { copiedId.value = '' }, 2000)
}
</script>

<template>
  <div>
    <div class="flex items-center justify-between mb-6">
      <h1 class="text-2xl font-bold" style="color: var(--text-primary)">Projects</h1>
      <button @click="showCreate = !showCreate"
        class="px-4 py-2 rounded-lg text-sm font-medium transition-colors"
        style="background-color: #3b82f6; color: white">
        New Project
      </button>
    </div>

    <!-- Create form -->
    <div v-if="showCreate" class="mb-6 p-4 rounded-lg border" style="background-color: var(--bg-secondary); border-color: var(--border-color)">
      <div class="space-y-3">
        <input v-model="newName" placeholder="Project name"
          class="w-full px-3 py-2 rounded-lg text-sm border"
          :style="{ backgroundColor: 'var(--bg-primary)', color: 'var(--text-primary)', borderColor: 'var(--border-color)' }"
        />
        <input v-model="newDesc" placeholder="Description (optional)"
          class="w-full px-3 py-2 rounded-lg text-sm border"
          :style="{ backgroundColor: 'var(--bg-primary)', color: 'var(--text-primary)', borderColor: 'var(--border-color)' }"
        />
        <div v-if="error" class="text-sm" style="color: #ef4444">{{ error }}</div>
        <div class="flex gap-2">
          <button @click="create" :disabled="creating || !newName"
            class="px-4 py-2 rounded-lg text-sm font-medium transition-colors"
            style="background-color: #3b82f6; color: white">
            {{ creating ? 'Creating...' : 'Create' }}
          </button>
          <button @click="showCreate = false"
            class="px-4 py-2 rounded-lg text-sm transition-colors"
            style="background-color: var(--bg-tertiary); color: var(--text-primary)">
            Cancel
          </button>
        </div>
      </div>
    </div>

    <!-- Project list -->
    <div v-if="projects.list.length" class="space-y-3">
      <div v-for="p in projects.list" :key="p.id"
        class="p-4 rounded-lg border flex items-center justify-between"
        :class="{ 'ring-2 ring-blue-500': projects.activeId === p.id }"
        style="background-color: var(--bg-secondary); border-color: var(--border-color)"
      >
        <div class="flex-1 min-w-0">
          <div class="flex items-center gap-2">
            <button @click="projects.setActive(p.id)"
              class="text-sm font-semibold truncate hover:underline"
              style="color: var(--text-primary)">
              {{ p.name }}
            </button>
            <span v-if="projects.activeId === p.id"
              class="text-xs px-1.5 py-0.5 rounded font-medium" style="background-color: #dbeafe; color: #1d4ed8">active</span>
          </div>
          <div class="text-xs mt-1 font-mono flex items-center gap-2" style="color: var(--text-secondary)">
            {{ p.api_key }}
            <button @click="copyKey(p.id, p.api_key)" class="hover:underline">
              {{ copiedId === p.id ? 'Copied!' : 'Copy' }}
            </button>
          </div>
        </div>
        <button @click="projects.deleteProject(p.id)"
          class="px-3 py-1.5 rounded-lg text-xs font-medium transition-colors"
          style="color: #ef4444">
          Delete
        </button>
      </div>
    </div>

    <div v-else class="text-center py-16" style="color: var(--text-secondary)">
      <p>No projects yet. Create one to start sending logs.</p>
    </div>
  </div>
</template>
