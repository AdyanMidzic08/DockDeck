<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { fetchContainers, runContainerAction, SessionExpiredError } from '../api/container.ts'
import type { ContainerAction } from '../types/container'
import type { Container } from '../types/container'

const emit = defineEmits<{ sessionExpired: [] }>()

const containers = ref<Container[]>([])
const errorMessage = ref('')
const busyContainerId = ref('')

const runningContainerCount = computed(() => {
  let runningCount = 0
  for (const container of containers.value) {
    if (container.state === 'running') {
      runningCount += 1
    }
  }
  return runningCount
})

function describeState(containerState: string) {
  if (containerState === 'running') {
    return { label: 'Läuft', textClass: 'text-running', blockClass: 'bg-running' }
  }
  if (containerState === 'restarting') {
    return { label: 'Startet neu', textClass: 'text-restarting', blockClass: 'bg-restarting' }
  }
  return { label: 'Gestoppt', textClass: 'text-exited', blockClass: 'bg-exited' }
}

async function loadContainers() {
  try {
    containers.value = await fetchContainers()
    errorMessage.value = ''
  } catch (error) {
    if (error instanceof SessionExpiredError) {
      emit('sessionExpired')
    }
    errorMessage.value = 'Container konnten nicht geladen werden'
  }
}

async function handleAction(containerId: string, containerAction: ContainerAction) {
  busyContainerId.value = containerId

  try {
    await runContainerAction(containerId, containerAction)
    await loadContainers()
  } catch (error) {
    if (error instanceof SessionExpiredError) {
      emit('sessionExpired')
    }
    errorMessage.value = 'Aktion fehlgeschlagen'
  }

  busyContainerId.value = ''
}

onMounted(loadContainers)
</script>

<template>
  <main class="mx-auto max-w-[1200px] px-4 py-12 xl:px-0">
    <h1 class="text-[32px]/10 font-semibold text-main">Container</h1>
    <p>{{ runningContainerCount }} von {{ containers.length }} laufen</p>
    <p v-if="errorMessage" role="alert" class="mt-4 text-unhealthy">{{ errorMessage }}</p>

    <div class="mt-6 overflow-x-auto">
      <table class="w-full border-separate border-spacing-x-0 border-spacing-y-1 text-left">
        <thead class="text-sm text-muted">
          <tr>
            <th class="w-12"><span class="sr-only">Farbe</span></th>
            <th class="px-4 font-semibold">Name</th>
            <th class="px-4 font-semibold">Status</th>
            <th class="px-4"><span class="sr-only">Aktionen</span></th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="container in containers" :key="container.id" class="h-[72px] bg-surface">
            <td class="ribbed w-12 min-w-12" :class="describeState(container.state).blockClass"></td>
            <td class="px-4">
              <div class="font-semibold text-accent">{{ container.name }}</div>
              <div class="font-mono text-[13px]/5">{{ container.image }}</div>
            </td>
            <td class="px-4 font-semibold" :class="describeState(container.state).textClass">
              {{ describeState(container.state).label }}
            </td>
            <td class="px-4 text-right whitespace-nowrap">
              <template v-if="container.state === 'running'">
                <button
                  class="button-secondary mr-2"
                  :disabled="busyContainerId !== ''"
                  @click="handleAction(container.id, 'restart')"
                >
                  Neustart
                </button>
                <button
                  class="button-secondary"
                  :disabled="busyContainerId !== ''"
                  @click="handleAction(container.id, 'stop')"
                >
                  Stoppen
                </button>
              </template>
              <button
                v-else
                class="button-primary"
                :disabled="busyContainerId !== ''"
                @click="handleAction(container.id, 'start')"
              >
                Starten
              </button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </main>
</template>
