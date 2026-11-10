
<template>
  <router-view />
</template>

<script setup>
import { onMounted, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'

const router = useRouter()

function handleSessionExpired() {
  const currentRoute = router.currentRoute.value

  // Public pages must remain accessible.
  if (currentRoute.meta.isLogin !== true) {
    return
  }

  if (currentRoute.name !== 'login') {
    router.replace({ name: 'login' })
  }
}

onMounted(() => {
  window.addEventListener(
    'session-expired',
    handleSessionExpired
  )
})

onUnmounted(() => {
  window.removeEventListener(
    'session-expired',
    handleSessionExpired
  )
})
</script>
