<template>
  <div>
    <p v-if="status === 'pending'">Loading...</p>
    <p v-else-if="error">Failed to load merchant profile: {{ error.message }}</p>

    <template v-else-if="profile">
      <div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 1rem;">
        <h1>{{ profile.store_name }}</h1>
        <div style="display: flex; gap: 1rem;">
          <NuxtLink :to="`/merchant-profiles/${profile.id}/edit`">Edit</NuxtLink>
          <button type="button" style="cursor: pointer;" @click="onDelete">Delete</button>
        </div>
      </div>

      <table style="border-collapse: collapse;">
        <tr>
          <th style="text-align: left; padding: 0.5rem; border-bottom: 1px solid #ddd;">Phone</th>
          <td style="padding: 0.5rem; border-bottom: 1px solid #ddd;">{{ profile.phone || '-' }}</td>
        </tr>
        <tr>
          <th style="text-align: left; padding: 0.5rem; border-bottom: 1px solid #ddd;">Address</th>
          <td style="padding: 0.5rem; border-bottom: 1px solid #ddd;">{{ profile.address || '-' }}</td>
        </tr>
        <tr>
          <th style="text-align: left; padding: 0.5rem; border-bottom: 1px solid #ddd;">City</th>
          <td style="padding: 0.5rem; border-bottom: 1px solid #ddd;">{{ profile.city || '-' }}</td>
        </tr>
        <tr>
          <th style="text-align: left; padding: 0.5rem; border-bottom: 1px solid #ddd;">Province</th>
          <td style="padding: 0.5rem; border-bottom: 1px solid #ddd;">{{ profile.province || '-' }}</td>
        </tr>
        <tr>
          <th style="text-align: left; padding: 0.5rem; border-bottom: 1px solid #ddd;">Postal Code</th>
          <td style="padding: 0.5rem; border-bottom: 1px solid #ddd;">{{ profile.postal_code || '-' }}</td>
        </tr>
        <tr v-if="profile.description">
          <th style="text-align: left; padding: 0.5rem; border-bottom: 1px solid #ddd;">Description</th>
          <td style="padding: 0.5rem; border-bottom: 1px solid #ddd; white-space: pre-wrap;">{{ profile.description }}</td>
        </tr>
        <tr>
          <th style="text-align: left; padding: 0.5rem; border-bottom: 1px solid #ddd;">Created</th>
          <td style="padding: 0.5rem; border-bottom: 1px solid #ddd;">{{ new Date(profile.created_at).toLocaleString() }}</td>
        </tr>
        <tr>
          <th style="text-align: left; padding: 0.5rem; border-bottom: 1px solid #ddd;">Updated</th>
          <td style="padding: 0.5rem; border-bottom: 1px solid #ddd;">{{ new Date(profile.updated_at).toLocaleString() }}</td>
        </tr>
      </table>
    </template>
  </div>
</template>

<script setup lang="ts">
const route = useRoute()
const router = useRouter()
const { getMerchantProfile, deleteMerchantProfile } = useMerchantProfiles()

const id = Number(route.params.id)
const { data: profile, error, status } = await getMerchantProfile(id)

async function onDelete() {
  if (!confirm('Are you sure you want to delete this merchant profile?')) return
  try {
    await deleteMerchantProfile(id)
    router.push('/merchant-profiles')
  } catch (e: any) {
    alert(e.data?.message || e.message || 'Failed to delete merchant profile')
  }
}
</script>
