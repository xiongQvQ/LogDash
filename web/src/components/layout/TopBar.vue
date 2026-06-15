<script setup>
import { useThemeStore } from '../../stores/theme'
const theme = useThemeStore()
</script>

<template>
  <header class="h-14 flex items-center justify-between px-6 border-b flex-shrink-0" style="background-color: var(--bg-secondary); border-color: var(--border-color)">
    <div class="text-sm" style="color: var(--text-secondary)">Self-hosted log management</div>
    <button
      @click="theme.toggle()"
      class="w-9 h-9 rounded-lg flex items-center justify-center transition-colors hover:opacity-80"
      style="background-color: var(--bg-tertiary)"
      :title="theme.dark ? 'Switch to light mode' : 'Switch to dark mode'"
    >
      <svg v-if="theme.dark" class="w-5 h-5" fill="none" stroke="currentColor" stroke-width="1.5" viewBox="0 0 24 24">
        <path stroke-linecap="round" stroke-linejoin="round" d="M12 3v1m0 16v1m9-9h-1M4 12H3m15.364 6.364l-.707-.707M6.343 6.343l-.707-.707m12.728 0l-.707.707M6.343 17.657l-.707.707M16 12a4 4 0 11-8 0 4 4 0 018 0z" />
      </svg>
      <svg v-else class="w-5 h-5" fill="none" stroke="currentColor" stroke-width="1.5" viewBox="0 0 24 24">
        <path stroke-linecap="round" stroke-linejoin="round" d="M20.354 15.354A9 9 0 018.646 3.646 9.003 9.003 0 0012 21a9.003 9.003 0 008.354-5.646z" />
      </svg>
    </button>
  </header>
</template>
