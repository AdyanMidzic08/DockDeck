<script setup lang="ts">
import { ref } from 'vue'
import AppLogo from './AppLogo.vue'

const emit = defineEmits<{ logout: [] }>()

const isDarkTheme = ref(document.documentElement.dataset.theme === 'dark')

function toggleTheme() {
  isDarkTheme.value = !isDarkTheme.value
  const themeName = isDarkTheme.value ? 'dark' : 'light'
  document.documentElement.dataset.theme = themeName
  localStorage.setItem('dockdeck-theme', themeName)
}
</script>

<template>
  <header class="border-b border-line bg-surface">
    <div class="mx-auto flex h-16 max-w-[1200px] items-center justify-between gap-4 px-4 xl:px-0">
      <AppLogo />
      <div class="flex items-center gap-4">
        <button class="cursor-pointer font-semibold text-main" @click="toggleTheme">
          {{ isDarkTheme ? '☀ Helles Design' : '☾ Dunkles Design' }}
        </button>
        <button class="button-secondary" @click="emit('logout')">Abmelden</button>
      </div>
    </div>
  </header>
</template>
