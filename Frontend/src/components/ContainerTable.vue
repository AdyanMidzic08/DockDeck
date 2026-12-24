<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { fetchContainers, runContainerAction } from '../api/container.ts'
import type { ContainerAction } from '../types/container'
import type { Container } from '../types/container'

const containers = ref<Container[]>([])
const errorMessage = ref('')
const busyContainerId = ref('')

async function loadContainers() {
  try {
    containers.value = await fetchContainers()
    errorMessage.value = ''
  } catch {
    errorMessage.value = 'Container konnten nicht geladen werden'
  }
}

async function handleAction(containerId: string, containerAction: ContainerAction) {
  busyContainerId.value = containerId

  try {
    await runContainerAction(containerId, containerAction)
    await loadContainers()
  } catch {
    errorMessage.value = 'Aktion fehlgeschlagen'
  }

  busyContainerId.value = ''
}

onMounted(loadContainers)
</script>

<template>
  <p v-if="errorMessage">{{ errorMessage }}</p>
  <table>
    <thead>
      <tr>
        <th>Name</th>
        <th>Image</th>
        <th>Status</th>
        <th>Aktionen</th>
      </tr>
    </thead>
    <tbody>
      <tr v-for="container in containers" :key="container.id">
        <td>{{ container.name }}</td>
        <td>{{ container.image }}</td>
        <td>{{ container.status }}</td>
        <td v-if="container.state === 'running'">
          <button :disabled="busyContainerId !== ''" @click="handleAction(container.id, 'stop')">
            Stoppen
          </button>
          <button :disabled="busyContainerId !== ''" @click="handleAction(container.id, 'restart')">
            Neu starten
          </button>
        </td>
        <td v-else>
          <button :disabled="busyContainerId !== ''" @click="handleAction(container.id, 'start')">
            Starten
          </button>
        </td>
      </tr>
    </tbody>
  </table>
</template>