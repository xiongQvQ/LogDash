<script setup>
import { ref } from 'vue'
import { useProjectsStore } from '../stores/projects'

const projects = useProjectsStore()
const step = ref(1)
const projectName = ref('my-app')
const newProject = ref(null)
const creating = ref(false)
const copied = ref(false)
const tokenInput = ref('')
const tokenSet = ref(!!localStorage.getItem('adminToken'))

// If admin token is not set, start at step 0 (token setup)
if (!tokenSet.value) {
  step.value = 0
}

function saveToken() {
  if (tokenInput.value) {
    localStorage.setItem('adminToken', tokenInput.value)
    tokenSet.value = true
    step.value = 1
  }
}

async function create() {
  creating.value = true
  try {
    newProject.value = await projects.createProject(projectName.value, 'My first project')
    projects.setActive(newProject.value.id)
    step.value = 2
  } catch (e) {
    alert('Failed: ' + e.message + '. Check your admin token in Settings.')
  } finally {
    creating.value = false
  }
}

async function copyCurl() {
  if (!newProject.value) return
  const cmd = `curl -X POST http://localhost:8080/api/v1/ingest \\
  -H "Content-Type: application/json" \\
  -H "X-Logdash-Token: ${newProject.value.api_key}" \\
  -d '{"service":"myapp","level":"INFO","message":"Hello LogWise!"}'`
  await navigator.clipboard.writeText(cmd)
  copied.value = true
  setTimeout(() => copied.value = false, 2000)
}
</script>

<template>
  <div class="max-w-2xl mx-auto py-12">
    <!-- Step 0: Admin Token -->
    <div v-if="step === 0" class="text-center">
      <div class="text-6xl mb-6">🔑</div>
      <h1 class="text-2xl font-bold mb-2" style="color: var(--text-primary)">Admin Token Required</h1>
      <p class="mb-4" style="color: var(--text-secondary)">
        Enter the admin token shown when you started the server.
      </p>
      <p class="mb-6 text-xs font-mono" style="color: var(--text-secondary)">
        Check your terminal for <code style="background-color: var(--bg-tertiary); padding: 2px 6px; border-radius: 4px">Generated admin token: ...</code><br/>
        or the value of <code style="background-color: var(--bg-tertiary); padding: 2px 6px; border-radius: 4px">LOGWISE_ADMIN_TOKEN</code>
      </p>
      <div class="max-w-sm mx-auto flex gap-2">
        <input v-model="tokenInput" type="password" placeholder="Paste admin token here"
          class="flex-1 px-4 py-3 rounded-lg text-sm border font-mono"
          :style="{ backgroundColor: 'var(--bg-secondary)', color: 'var(--text-primary)', borderColor: 'var(--border-color)' }"
          @keyup.enter="saveToken" />
        <button @click="saveToken" :disabled="!tokenInput"
          class="px-6 py-3 rounded-lg text-sm font-semibold" style="background-color: #3b82f6; color: white">
          Save
        </button>
      </div>
    </div>

    <!-- Step 1: Create Project -->
    <div v-if="step === 1" class="text-center">
      <div class="text-6xl mb-6">📋</div>
      <h1 class="text-2xl font-bold mb-2" style="color: var(--text-primary)">Welcome to LogWise</h1>
      <p class="mb-8" style="color: var(--text-secondary)">
        Self-hosted log management that just works.<br />
        Create your first project to get started.
      </p>

      <div class="max-w-sm mx-auto space-y-4">
        <input v-model="projectName" placeholder="Project name (e.g. my-app)"
          class="w-full px-4 py-3 rounded-lg text-sm border text-center"
          :style="{ backgroundColor: 'var(--bg-secondary)', color: 'var(--text-primary)', borderColor: 'var(--border-color)' }"
          @keyup.enter="create" />
        <button @click="create" :disabled="creating || !projectName"
          class="w-full px-6 py-3 rounded-lg text-sm font-semibold" style="background-color: #3b82f6; color: white">
          {{ creating ? 'Creating...' : 'Create Project' }}
        </button>
      </div>
    </div>

    <!-- Step 2: Send your first log -->
    <div v-if="step === 2" class="text-center">
      <div class="text-6xl mb-6">🚀</div>
      <h2 class="text-xl font-bold mb-2" style="color: var(--text-primary)">Project created!</h2>
      <p class="mb-2" style="color: var(--text-secondary)">
        <span class="font-mono text-sm" style="color: var(--text-primary)">{{ newProject?.name }}</span>
      </p>
      <p class="mb-6" style="color: var(--text-secondary)">Copy this command to send your first log:</p>

      <div class="max-w-lg mx-auto">
        <pre class="p-4 rounded-lg text-left text-xs font-mono mb-4 overflow-x-auto"
             style="background-color: var(--bg-tertiary); color: var(--text-primary)">curl -X POST http://localhost:8080/api/v1/ingest \
  -H "Content-Type: application/json" \
  -H "X-Logdash-Token: {{ newProject?.api_key }}" \
  -d '{"service":"myapp","level":"INFO","message":"Hello LogWise!"}'</pre>

        <div class="flex gap-3 justify-center">
          <button @click="copyCurl"
            class="px-4 py-2 rounded-lg text-sm font-medium" style="background-color: var(--bg-tertiary); color: var(--text-primary)">
            {{ copied ? 'Copied!' : 'Copy' }}
          </button>
          <button @click="step = 3"
            class="px-4 py-2 rounded-lg text-sm font-medium" style="background-color: #3b82f6; color: white">
            Done
          </button>
        </div>
      </div>
    </div>

    <!-- Step 3: All done -->
    <div v-if="step === 3" class="text-center">
      <div class="text-6xl mb-6">✅</div>
      <h2 class="text-xl font-bold mb-2" style="color: var(--text-primary)">You're all set!</h2>
      <p class="mb-6" style="color: var(--text-secondary)">
        Logs will appear as you send them.<br />
        Add more services by using different <code>service</code> values in the API.
      </p>
      <router-link to="/logs"
        class="inline-block px-6 py-3 rounded-lg text-sm font-semibold" style="background-color: #3b82f6; color: white">
        View Logs →
      </router-link>
      <p class="mt-4 text-xs" style="color: var(--text-secondary)">
        Tip: add <code>-v /var/run/docker.sock:/var/run/docker.sock</code> to auto-discover Docker container logs
      </p>
    </div>
  </div>
</template>
