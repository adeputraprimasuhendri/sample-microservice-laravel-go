<template>
  <div>
    <h1>Profile</h1>

    <p v-if="loading">Loading profile...</p>
    <p v-else-if="errorMsg" style="color: red;">{{ errorMsg }}</p>

    <template v-else-if="user">
      <table style="border-collapse: collapse;">
        <tbody>
          <tr>
            <th style="text-align: left; padding: 0.5rem; border-bottom: 1px solid #ddd;">ID</th>
            <td style="padding: 0.5rem; border-bottom: 1px solid #ddd;">{{ user.id }}</td>
          </tr>
          <tr>
            <th style="text-align: left; padding: 0.5rem; border-bottom: 1px solid #ddd;">Name</th>
            <td style="padding: 0.5rem; border-bottom: 1px solid #ddd;">{{ user.name }}</td>
          </tr>
          <tr>
            <th style="text-align: left; padding: 0.5rem; border-bottom: 1px solid #ddd;">Email</th>
            <td style="padding: 0.5rem; border-bottom: 1px solid #ddd;">{{ user.email }}</td>
          </tr>
          <tr>
            <th style="text-align: left; padding: 0.5rem; border-bottom: 1px solid #ddd;">Email Verified</th>
            <td style="padding: 0.5rem; border-bottom: 1px solid #ddd;">
              {{ user.email_verified_at ? new Date(user.email_verified_at).toLocaleString() : 'Not verified' }}
            </td>
          </tr>
          <tr>
            <th style="text-align: left; padding: 0.5rem; border-bottom: 1px solid #ddd;">Registered At</th>
            <td style="padding: 0.5rem; border-bottom: 1px solid #ddd;">{{ new Date(user.created_at).toLocaleString() }}</td>
          </tr>
        </tbody>
      </table>

      <div style="margin-top: 1.5rem;">
        <button @click="onLogout" style="padding: 0.5rem 1.5rem;">Logout</button>
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
const router = useRouter()
const { getProfile } = useAuth()
const { token, user, clearAuth } = useAuthState()

const loading = ref(true)
const errorMsg = ref('')

onMounted(async () => {
  if (!token.value) {
    router.push('/login')
    return
  }

  try {
    const profile = await getProfile(token.value)
    user.value = profile
  } catch (e: any) {
    if (e.status === 401) {
      clearAuth()
      router.push('/login')
      return
    }
    errorMsg.value = e.data?.message || e.message || 'Failed to load profile'
  } finally {
    loading.value = false
  }
})

function onLogout() {
  clearAuth()
  router.push('/login')
}
</script>
