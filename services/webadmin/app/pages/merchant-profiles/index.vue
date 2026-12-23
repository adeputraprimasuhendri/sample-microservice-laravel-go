<template>
  <div class="px-4 sm:px-6 lg:px-8 py-8">
    <!-- Header -->
    <div class="sm:flex sm:items-start sm:justify-between mb-8">
      <div>
        <h1 class="text-xl font-semibold text-gray-900">Merchant Profiles</h1>
        <p class="mt-1 text-sm text-gray-500">Manage all registered merchants and their store profiles.</p>
      </div>
      <div class="mt-4 sm:mt-0">
        <NuxtLink to="/merchant-profiles/create" class="inline-flex items-center gap-x-1.5 rounded-lg bg-indigo-600 px-3.5 py-2 text-sm font-semibold text-white shadow-sm hover:bg-indigo-500 transition-colors">
          <svg class="size-4" viewBox="0 0 20 20" fill="currentColor"><path d="M10.75 4.75a.75.75 0 0 0-1.5 0v4.5h-4.5a.75.75 0 0 0 0 1.5h4.5v4.5a.75.75 0 0 0 1.5 0v-4.5h4.5a.75.75 0 0 0 0-1.5h-4.5v-4.5Z" /></svg>
          New Merchant
        </NuxtLink>
      </div>
    </div>

    <!-- Filters Card -->
    <div class="rounded-xl bg-white shadow-sm ring-1 ring-gray-900/5 p-5 mb-6">
      <div class="flex gap-4 flex-wrap items-end">
        <div>
          <label class="block text-xs font-medium text-gray-500 mb-1">Search</label>
          <input v-model="filters.q" type="text" placeholder="Store name..." class="rounded-lg border-0 px-3 py-2 text-sm text-gray-900 ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-indigo-600">
        </div>
        <div>
          <label class="block text-xs font-medium text-gray-500 mb-1">City</label>
          <input v-model="filters.city" type="text" placeholder="Filter by city..." class="rounded-lg border-0 px-3 py-2 text-sm text-gray-900 ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-indigo-600">
        </div>
        <div>
          <label class="block text-xs font-medium text-gray-500 mb-1">Sort</label>
          <select v-model="filters.sort" class="rounded-lg border-0 px-3 py-2 text-sm text-gray-900 ring-1 ring-inset ring-gray-300 focus:ring-2 focus:ring-inset focus:ring-indigo-600">
            <option value="newest">Newest</option>
            <option value="oldest">Oldest</option>
            <option value="store_name">Store Name</option>
          </select>
        </div>
      </div>
    </div>

    <p v-if="status === 'pending'" class="text-sm text-gray-500">Loading...</p>
    <p v-else-if="error" class="text-sm text-red-600">Failed to load merchant profiles: {{ error.message }}</p>

    <template v-else-if="result && result.data.length">
      <!-- Table Card -->
      <div class="rounded-xl bg-white shadow-sm ring-1 ring-gray-900/5">
        <div class="overflow-x-auto">
          <table class="min-w-full divide-y divide-gray-200">
            <thead class="bg-gray-50/50">
              <tr>
                <th scope="col" class="py-3 pr-3 pl-6 text-left text-xs font-semibold uppercase tracking-wider text-gray-500">Store</th>
                <th scope="col" class="px-3 py-3 text-left text-xs font-semibold uppercase tracking-wider text-gray-500">Phone</th>
                <th scope="col" class="px-3 py-3 text-left text-xs font-semibold uppercase tracking-wider text-gray-500">City</th>
                <th scope="col" class="px-3 py-3 text-left text-xs font-semibold uppercase tracking-wider text-gray-500">Province</th>
                <th scope="col" class="py-3 pr-6 pl-3"><span class="sr-only">Actions</span></th>
              </tr>
            </thead>
            <tbody class="divide-y divide-gray-100">
              <tr v-for="m in result.data" :key="m.id" class="hover:bg-gray-50/50 transition-colors">
                <td class="py-3.5 pr-3 pl-6 text-sm whitespace-nowrap">
                  <div class="flex items-center gap-x-3">
                    <div class="size-9 flex-none rounded-lg bg-gradient-to-br from-indigo-500 to-purple-600 flex items-center justify-center text-xs font-bold text-white uppercase shadow-sm">
                      {{ m.store_name?.charAt(0) }}
                    </div>
                    <NuxtLink :to="`/merchant-profiles/${m.id}`" class="font-medium text-indigo-600 hover:text-indigo-500">{{ m.store_name }}</NuxtLink>
                  </div>
                </td>
                <td class="px-3 py-3.5 text-sm whitespace-nowrap text-gray-500">{{ m.phone || '-' }}</td>
                <td class="px-3 py-3.5 text-sm whitespace-nowrap text-gray-500">{{ m.city || '-' }}</td>
                <td class="px-3 py-3.5 text-sm whitespace-nowrap text-gray-500">{{ m.province || '-' }}</td>
                <td class="py-3.5 pr-6 pl-3 text-right text-sm whitespace-nowrap">
                  <NuxtLink :to="`/merchant-profiles/${m.id}`" class="text-xs font-semibold text-indigo-600 hover:text-indigo-500">View</NuxtLink>
                  <span class="mx-2 text-gray-200">|</span>
                  <NuxtLink :to="`/merchant-profiles/${m.id}/edit`" class="text-xs font-semibold text-indigo-600 hover:text-indigo-500">Edit</NuxtLink>
                  <span class="mx-2 text-gray-200">|</span>
                  <button type="button" class="text-xs font-semibold text-red-600 hover:text-red-500 cursor-pointer" @click="onDelete(m.id)">Delete</button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <!-- Pagination -->
        <div v-if="result.last_page > 1" class="border-t border-gray-100 px-6 py-4 flex items-center justify-between">
          <div class="text-sm text-gray-500">
            Page <span class="font-medium text-gray-900">{{ result.current_page }}</span> of <span class="font-medium text-gray-900">{{ result.last_page }}</span> &middot; {{ result.total }} total
          </div>
          <div class="flex gap-x-3">
            <button :disabled="filters.page! <= 1" class="rounded-lg bg-white px-3.5 py-2 text-sm font-semibold text-gray-700 shadow-sm ring-1 ring-inset ring-gray-300 hover:bg-gray-50 disabled:opacity-50 transition-colors" @click="filters.page = filters.page! - 1">Previous</button>
            <button :disabled="filters.page! >= result.last_page" class="rounded-lg bg-white px-3.5 py-2 text-sm font-semibold text-gray-700 shadow-sm ring-1 ring-inset ring-gray-300 hover:bg-gray-50 disabled:opacity-50 transition-colors" @click="filters.page = filters.page! + 1">Next</button>
          </div>
        </div>
      </div>
    </template>

    <!-- Empty State -->
    <div v-else class="rounded-xl bg-white shadow-sm ring-1 ring-gray-900/5 px-6 py-16 text-center">
      <svg class="mx-auto size-12 text-gray-300" viewBox="0 0 20 20" fill="currentColor"><path fill-rule="evenodd" d="M6 3.75A2.75 2.75 0 0 1 8.75 1h2.5A2.75 2.75 0 0 1 14 3.75v.443c.572.055 1.14.122 1.706.2C17.053 4.582 18 5.75 18 7.07v3.469c0 1.126-.694 2.191-1.83 2.54-1.952.599-4.024.921-6.17.921s-4.219-.322-6.17-.921C2.694 12.73 2 11.665 2 10.539V7.07c0-1.321.947-2.489 2.294-2.676A41.047 41.047 0 0 1 6 4.193V3.75Zm6.5 0v.325a41.622 41.622 0 0 0-5 0V3.75c0-.69.56-1.25 1.25-1.25h2.5c.69 0 1.25.56 1.25 1.25ZM10 10a1 1 0 0 0-1 1v.01a1 1 0 0 0 1 1h.01a1 1 0 0 0 1-1V11a1 1 0 0 0-1-1H10Z" clip-rule="evenodd" /><path d="M3 15.055v-.684c.126.053.255.1.39.142 2.092.642 4.313.987 6.61.987 2.297 0 4.518-.345 6.61-.987.135-.041.264-.089.39-.142v.684c0 1.347-.985 2.53-2.363 2.686a41.454 41.454 0 0 1-9.274 0C3.985 17.585 3 16.402 3 15.055Z" /></svg>
      <p class="mt-3 text-sm font-medium text-gray-900">No merchant profiles yet</p>
      <p class="mt-1 text-xs text-gray-500">Get started by creating a new merchant profile.</p>
    </div>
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
