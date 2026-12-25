<script setup lang="ts">
import { ref } from 'vue'
import { login } from '../api/auth'
import AppLogo from './AppLogo.vue'

const emit = defineEmits<{ loggedIn: [] }>()

const username = ref('')
const password = ref('')
const errorMessage = ref('')
const isSubmitting = ref(false)

async function handleSubmit() {
  isSubmitting.value = true
  errorMessage.value = ''

  try {
    await login(username.value, password.value)
    emit('loggedIn')
  } catch (error) {
    errorMessage.value = error instanceof Error ? error.message : 'Anmeldung fehlgeschlagen'
  }

  isSubmitting.value = false
}
</script>

<template>
  <main class="grid min-h-screen lg:grid-cols-2">
    <div class="hidden flex-col justify-center gap-4 lg:flex" aria-hidden="true">
      <div class="ribbed h-44 w-[55.5%] bg-accent"></div>
      <div class="ribbed h-44 w-[89%] bg-accent"></div>
      <div class="ribbed h-44 w-[72%] bg-accent"></div>
    </div>

    <div class="flex items-center justify-center px-4">
      <form class="w-full max-w-[352px]" @submit.prevent="handleSubmit">
        <AppLogo />
        <h1 class="mt-6 text-[32px]/10 font-semibold text-main">Anmelden</h1>

        <label class="mt-5 block text-sm font-semibold text-main">
          Benutzername
          <input v-model="username" type="text" autocomplete="username" required class="text-field" />
        </label>

        <label class="mt-6 block text-sm font-semibold text-main">
          Passwort
          <input
            v-model="password"
            type="password"
            autocomplete="current-password"
            required
            class="text-field"
          />
        </label>

        <p v-if="errorMessage" role="alert" class="mt-3 text-sm text-unhealthy">{{ errorMessage }}</p>

        <button type="submit" :disabled="isSubmitting" class="button-primary mt-5 w-full">
          Anmelden
        </button>
      </form>
    </div>
  </main>
</template>
