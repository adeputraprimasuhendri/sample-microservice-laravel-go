<template>
  <div>
    <div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 1rem;">
      <h1>Merchant Profiles</h1>
      <NuxtLink to="/merchant-profiles/create">+ New Merchant</NuxtLink>
    </div>

    <!-- Filters -->
    <div style="display: flex; gap: 1rem; flex-wrap: wrap; margin-bottom: 1rem; padding: 1rem; border: 1px solid #ddd;">
      <div>
        <label>Search</label><br>
        <input v-model="filters.q" type="text" placeholder="Store name..." style="padding: 0.5rem;">
      </div>
      <div>
        <label>City</label><br>
        <input v-model="filters.city" type="text" placeholder="Filter by city..." style="padding: 0.5rem;">
      </div>
      <div>
        <label>Sort</label><br>
        <select v-model="filters.sort" style="padding: 0.5rem;">
          <option value="newest">Newest</option>
          <option value="oldest">Oldest</option>
          <option value="store_name">Store Name</option>
        </select>
      </div>
    </div>

    <p v-if="status === 'pending'">Loading...</p>
    <p v-else-if="error">Failed to load merchant profiles: {{ error.message }}</p>

    <template v-else-if="result && result.data.length">
      <table style="width: 100%; border-collapse: collapse;">
        <thead>
          <tr>
            <th style="text-align: left; padding: 0.5rem; border-bottom: 2px solid #ddd;">Store Name</th>
            <th style="text-align: left; padding: 0.5rem; border-bottom: 2px solid #ddd;">Phone</th>
            <th style="text-align: left; padding: 0.5rem; border-bottom: 2px solid #ddd;">City</th>
            <th style="text-align: left; padding: 0.5rem; border-bottom: 2px solid #ddd;">Province</th>
            <th style="text-align: right; padding: 0.5rem; border-bottom: 2px solid #ddd;">Actions</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="m in result.data" :key="m.id">
            <td style="padding: 0.5rem; border-bottom: 1px solid #eee;">
              <NuxtLink :to="`/merchant-profiles/${m.id}`">{{ m.store_name }}</NuxtLink>
            </td>
            <td style="padding: 0.5rem; border-bottom: 1px solid #eee;">{{ m.phone || '-' }}</td>
            <td style="padding: 0.5rem; border-bottom: 1px solid #eee;">{{ m.city || '-' }}</td>
            <td style="padding: 0.5rem; border-bottom: 1px solid #eee;">{{ m.province || '-' }}</td>
            <td style="padding: 0.5rem; border-bottom: 1px solid #eee; text-align: right;">
              <NuxtLink :to="`/merchant-profiles/${m.id}`">View</NuxtLink>
              &nbsp;
              <NuxtLink :to="`/merchant-profiles/${m.id}/edit`">Edit</NuxtLink>
              &nbsp;
              <button type="button" style="cursor: pointer;" @click="onDelete(m.id)">Delete</button>
            </td>
          </tr>
        </tbody>
      </table>

      <!-- Pagination -->
      <div v-if="result.last_page > 1" style="display: flex; gap: 0.5rem; margin-top: 1rem; align-items: center;">
        <button :disabled="filters.page! <= 1" @click="filters.page = filters.page! - 1">Previous</button>
        <span>Page {{ result.current_page }} of {{ result.last_page }} ({{ result.total }} total)</span>
        <button :disabled="filters.page! >= result.last_page" @click="filters.page = filters.page! + 1">Next</button>
      </div>
    </template>

    <p v-else>No merchant profiles yet.</p>
  </div>
</template>

<script setup lang="ts">
import type { MerchantProfileIndexParams } from '~/composables/useMerchantProfiles'

const { getMerchantProfiles, deleteMerchantProfile } = useMerchantProfiles()

const filters = reactive<MerchantProfileIndexParams>({
  q: '',
  city: '',
  sort: 'newest',
  page: 1,
})

watch([() => filters.q, () => filters.city, () => filters.sort], () => {
  filters.page = 1
})

const { data: result, error, status, refresh } = await getMerchantProfiles(filters)

async function onDelete(id: number) {
  if (!confirm('Are you sure you want to delete this merchant profile?')) return
  try {
    await deleteMerchantProfile(id)
    await refresh()
  } catch (e: any) {
    alert(e.data?.message || e.message || 'Failed to delete merchant profile')
  }
}
</script>
