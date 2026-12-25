<script setup lang="ts">
import { ref } from 'vue'
import { getToken, logout } from './api/auth'
import AppHeader from './components/AppHeader.vue'
import ContainerTable from './components/ContainerTable.vue'
import LoginForm from './components/LoginForm.vue'

const isLoggedIn = ref(getToken() !== null)

function handleLogout() {
  logout()
  isLoggedIn.value = false
}
</script>

<template>
  <LoginForm v-if="!isLoggedIn" @logged-in="isLoggedIn = true" />

  <template v-else>
    <AppHeader @logout="handleLogout" />
    <ContainerTable @session-expired="handleLogout" />
  </template>
</template>
