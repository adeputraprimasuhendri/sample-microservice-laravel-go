<template>
  <div class="px-4 sm:px-6 lg:px-8 py-8">
    <p v-if="status === 'pending'" class="text-sm text-gray-500">Loading...</p>
    <p v-else-if="error" class="text-sm text-red-600">Failed to load merchant profile: {{ error.message }}</p>

    <template v-else-if="profile">
      <!-- Breadcrumb -->
      <nav class="mb-6">
        <ol class="flex items-center gap-x-2 text-sm text-gray-500">
          <li><NuxtLink to="/merchant-profiles" class="hover:text-gray-700">Merchants</NuxtLink></li>
          <li><svg class="size-4 shrink-0 text-gray-400" viewBox="0 0 20 20" fill="currentColor"><path fill-rule="evenodd" d="M8.22 5.22a.75.75 0 0 1 1.06 0l4.25 4.25a.75.75 0 0 1 0 1.06l-4.25 4.25a.75.75 0 0 1-1.06-1.06L11.94 10 8.22 6.28a.75.75 0 0 1 0-1.06Z" clip-rule="evenodd" /></svg></li>
          <li class="text-gray-900 font-medium">{{ profile.store_name }}</li>
        </ol>
      </nav>

      <!-- Header Card -->
      <div class="rounded-xl bg-white shadow-sm ring-1 ring-gray-900/5 p-6 mb-8">
        <div class="sm:flex sm:items-start sm:justify-between">
          <div class="flex items-start gap-x-5">
            <div class="size-16 flex-none rounded-xl bg-gradient-to-br from-indigo-500 to-purple-600 flex items-center justify-center text-xl font-bold text-white uppercase shadow-lg shadow-indigo-500/25">
              {{ profile.store_name?.charAt(0) }}
            </div>
            <div>
              <h1 class="text-xl font-semibold text-gray-900">{{ profile.store_name }}</h1>
              <div class="mt-1.5 flex flex-wrap items-center gap-x-3 gap-y-1">
                <span v-if="profile.phone" class="inline-flex items-center rounded-md bg-gray-50 px-2 py-0.5 text-xs font-medium text-gray-600 ring-1 ring-inset ring-gray-500/10">{{ profile.phone }}</span>
                <span v-if="profile.city" class="inline-flex items-center rounded-md bg-indigo-50 px-2 py-0.5 text-xs font-medium text-indigo-700 ring-1 ring-inset ring-indigo-700/10">{{ profile.city }}<span v-if="profile.province">, {{ profile.province }}</span></span>
              </div>
            </div>
          </div>
          <div class="mt-4 sm:mt-0 flex items-center gap-x-3">
            <NuxtLink :to="`/merchant-profiles/${profile.id}/edit`" class="inline-flex items-center gap-x-1.5 rounded-lg bg-white px-3.5 py-2 text-sm font-semibold text-gray-700 shadow-sm ring-1 ring-inset ring-gray-300 hover:bg-gray-50 transition-colors">
              <svg class="size-4 text-gray-400" viewBox="0 0 20 20" fill="currentColor"><path d="m5.433 13.917 1.262-3.155A4 4 0 0 1 7.58 9.42l6.92-6.918a2.121 2.121 0 0 1 3 3l-6.92 6.918c-.383.383-.84.685-1.343.886l-3.154 1.262a.5.5 0 0 1-.65-.65Z" /><path d="M3.5 5.75c0-.69.56-1.25 1.25-1.25H10A.75.75 0 0 0 10 3H4.75A2.75 2.75 0 0 0 2 5.75v9.5A2.75 2.75 0 0 0 4.75 18h9.5A2.75 2.75 0 0 0 17 15.25V10a.75.75 0 0 0-1.5 0v5.25c0 .69-.56 1.25-1.25 1.25h-9.5c-.69 0-1.25-.56-1.25-1.25v-9.5Z" /></svg>
              Edit
            </NuxtLink>
            <button type="button" class="inline-flex items-center gap-x-1.5 rounded-lg bg-red-600 px-3.5 py-2 text-sm font-semibold text-white shadow-sm hover:bg-red-500 transition-colors cursor-pointer" @click="onDelete">
              <svg class="size-4" viewBox="0 0 20 20" fill="currentColor"><path fill-rule="evenodd" d="M8.75 1A2.75 2.75 0 0 0 6 3.75v.443c-.795.077-1.584.176-2.365.298a.75.75 0 1 0 .23 1.482l.149-.022.841 10.518A2.75 2.75 0 0 0 7.596 19h4.807a2.75 2.75 0 0 0 2.742-2.53l.841-10.52.149.023a.75.75 0 0 0 .23-1.482A41.03 41.03 0 0 0 14 4.193V3.75A2.75 2.75 0 0 0 11.25 1h-2.5ZM10 4c.84 0 1.673.025 2.5.075V3.75c0-.69-.56-1.25-1.25-1.25h-2.5c-.69 0-1.25.56-1.25 1.25v.325C8.327 4.025 9.16 4 10 4ZM8.58 7.72a.75.75 0 0 0-1.5.06l.3 7.5a.75.75 0 1 0 1.5-.06l-.3-7.5Zm4.34.06a.75.75 0 1 0-1.5-.06l-.3 7.5a.75.75 0 1 0 1.5.06l.3-7.5Z" clip-rule="evenodd" /></svg>
              Delete
            </button>
          </div>
        </div>
      </div>

      <!-- Stats Row -->
      <div class="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3 mb-8">
        <div class="rounded-xl bg-white shadow-sm ring-1 ring-gray-900/5 p-5">
          <div class="flex items-center gap-x-3">
            <div class="rounded-lg bg-blue-50 p-2.5">
              <svg class="size-5 text-blue-600" viewBox="0 0 20 20" fill="currentColor"><path fill-rule="evenodd" d="M2 3.5A1.5 1.5 0 0 1 3.5 2h1.148a1.5 1.5 0 0 1 1.465 1.175l.716 3.223a1.5 1.5 0 0 1-1.052 1.767l-.933.267c-.41.117-.643.555-.48.95a11.542 11.542 0 0 0 6.254 6.254c.395.163.833-.07.95-.48l.267-.933a1.5 1.5 0 0 1 1.767-1.052l3.223.716A1.5 1.5 0 0 1 18 15.352V16.5a1.5 1.5 0 0 1-1.5 1.5H15c-1.149 0-2.263-.15-3.326-.43A13.022 13.022 0 0 1 2.43 8.326 13.019 13.019 0 0 1 2 5V3.5Z" clip-rule="evenodd" /></svg>
            </div>
            <div>
              <p class="text-xs font-medium text-gray-500">Phone</p>
              <p class="text-sm font-semibold text-gray-900">{{ profile.phone || '-' }}</p>
            </div>
          </div>
        </div>
        <div class="rounded-xl bg-white shadow-sm ring-1 ring-gray-900/5 p-5">
          <div class="flex items-center gap-x-3">
            <div class="rounded-lg bg-amber-50 p-2.5">
              <svg class="size-5 text-amber-600" viewBox="0 0 20 20" fill="currentColor"><path fill-rule="evenodd" d="m9.69 18.933.003.001C9.89 19.02 10 19 10 19s.11.02.308-.066l.002-.001.006-.003.018-.008a5.741 5.741 0 0 0 .281-.14c.186-.096.446-.24.757-.433.62-.384 1.445-.966 2.274-1.765C15.302 14.988 17 12.493 17 9A7 7 0 1 0 3 9c0 3.492 1.698 5.988 3.355 7.584a13.731 13.731 0 0 0 2.273 1.765 11.842 11.842 0 0 0 .976.544l.062.029.018.008.006.003ZM10 11.25a2.25 2.25 0 1 0 0-4.5 2.25 2.25 0 0 0 0 4.5Z" clip-rule="evenodd" /></svg>
            </div>
            <div>
              <p class="text-xs font-medium text-gray-500">Location</p>
              <p class="text-sm font-semibold text-gray-900">{{ profile.city || '-' }}<span v-if="profile.province">, {{ profile.province }}</span></p>
            </div>
          </div>
        </div>
        <div class="rounded-xl bg-white shadow-sm ring-1 ring-gray-900/5 p-5">
          <div class="flex items-center gap-x-3">
            <div class="rounded-lg bg-emerald-50 p-2.5">
              <svg class="size-5 text-emerald-600" viewBox="0 0 20 20" fill="currentColor"><path fill-rule="evenodd" d="M5.75 2a.75.75 0 0 1 .75.75V4h7V2.75a.75.75 0 0 1 1.5 0V4h.25A2.75 2.75 0 0 1 18 6.75v8.5A2.75 2.75 0 0 1 15.25 18H4.75A2.75 2.75 0 0 1 2 15.25v-8.5A2.75 2.75 0 0 1 4.75 4H5V2.75A.75.75 0 0 1 5.75 2Zm-1 5.5c-.69 0-1.25.56-1.25 1.25v6.5c0 .69.56 1.25 1.25 1.25h10.5c.69 0 1.25-.56 1.25-1.25v-6.5c0-.69-.56-1.25-1.25-1.25H4.75Z" clip-rule="evenodd" /></svg>
            </div>
            <div>
              <p class="text-xs font-medium text-gray-500">Joined</p>
              <p class="text-sm font-semibold text-gray-900">{{ new Date(profile.created_at).toLocaleDateString() }}</p>
            </div>
          </div>
        </div>
      </div>

      <!-- Details Grid -->
      <div class="grid grid-cols-1 lg:grid-cols-3 gap-8 mb-8">
        <!-- Details Card -->
        <div class="lg:col-span-2 rounded-xl bg-white shadow-sm ring-1 ring-gray-900/5">
          <div class="border-b border-gray-100 px-6 py-4">
            <h2 class="text-sm font-semibold text-gray-900">Store Details</h2>
          </div>
          <dl class="divide-y divide-gray-100 px-6">
            <div class="py-3.5 sm:grid sm:grid-cols-3 sm:gap-4">
              <dt class="text-sm font-medium text-gray-500">Phone</dt>
              <dd class="mt-1 text-sm text-gray-900 sm:col-span-2 sm:mt-0">{{ profile.phone || '-' }}</dd>
            </div>
            <div class="py-3.5 sm:grid sm:grid-cols-3 sm:gap-4">
              <dt class="text-sm font-medium text-gray-500">Address</dt>
              <dd class="mt-1 text-sm text-gray-900 sm:col-span-2 sm:mt-0">{{ profile.address || '-' }}</dd>
            </div>
            <div class="py-3.5 sm:grid sm:grid-cols-3 sm:gap-4">
              <dt class="text-sm font-medium text-gray-500">City</dt>
              <dd class="mt-1 text-sm text-gray-900 sm:col-span-2 sm:mt-0">{{ profile.city || '-' }}</dd>
            </div>
            <div class="py-3.5 sm:grid sm:grid-cols-3 sm:gap-4">
              <dt class="text-sm font-medium text-gray-500">Province</dt>
              <dd class="mt-1 text-sm text-gray-900 sm:col-span-2 sm:mt-0">{{ profile.province || '-' }}</dd>
            </div>
            <div class="py-3.5 sm:grid sm:grid-cols-3 sm:gap-4">
              <dt class="text-sm font-medium text-gray-500">Postal Code</dt>
              <dd class="mt-1 text-sm text-gray-900 sm:col-span-2 sm:mt-0 font-mono">{{ profile.postal_code || '-' }}</dd>
            </div>
            <div class="py-3.5 sm:grid sm:grid-cols-3 sm:gap-4">
              <dt class="text-sm font-medium text-gray-500">Created</dt>
              <dd class="mt-1 text-sm text-gray-900 sm:col-span-2 sm:mt-0">{{ new Date(profile.created_at).toLocaleString() }}</dd>
            </div>
            <div class="py-3.5 sm:grid sm:grid-cols-3 sm:gap-4">
              <dt class="text-sm font-medium text-gray-500">Updated</dt>
              <dd class="mt-1 text-sm text-gray-900 sm:col-span-2 sm:mt-0">{{ new Date(profile.updated_at).toLocaleString() }}</dd>
            </div>
          </dl>
        </div>

        <!-- Description Card -->
        <div class="rounded-xl bg-white shadow-sm ring-1 ring-gray-900/5">
          <div class="border-b border-gray-100 px-6 py-4">
            <h2 class="text-sm font-semibold text-gray-900">Description</h2>
          </div>
          <div class="px-6 py-4">
            <p v-if="profile.description" class="text-sm text-gray-700 leading-relaxed whitespace-pre-wrap">{{ profile.description }}</p>
            <p v-else class="text-sm text-gray-400 italic">No description provided.</p>
          </div>
        </div>
      </div>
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
