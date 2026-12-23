<template>
  <div class="px-4 sm:px-6 lg:px-8 py-8">
    <!-- Breadcrumb -->
    <nav class="mb-6">
      <ol class="flex items-center gap-x-2 text-sm text-gray-500">
        <li><NuxtLink to="/merchant-profiles" class="hover:text-gray-700">Merchants</NuxtLink></li>
        <li><svg class="size-4 shrink-0 text-gray-400" viewBox="0 0 20 20" fill="currentColor"><path fill-rule="evenodd" d="M8.22 5.22a.75.75 0 0 1 1.06 0l4.25 4.25a.75.75 0 0 1 0 1.06l-4.25 4.25a.75.75 0 0 1-1.06-1.06L11.94 10 8.22 6.28a.75.75 0 0 1 0-1.06Z" clip-rule="evenodd" /></svg></li>
        <li class="text-gray-900 font-medium">New Merchant</li>
      </ol>
    </nav>

    <form @submit.prevent="onSubmit">
      <!-- Store Information Card -->
      <div class="rounded-xl bg-white shadow-sm ring-1 ring-gray-900/5 mb-8">
        <div class="border-b border-gray-100 px-6 py-4">
          <h2 class="text-sm font-semibold text-gray-900">Store Information</h2>
          <p class="mt-0.5 text-xs text-gray-500">Basic details about the merchant store.</p>
        </div>
        <div class="px-6 py-5">
          <div class="grid grid-cols-1 gap-x-6 gap-y-5 sm:grid-cols-6">
            <div class="sm:col-span-4">
              <label for="store_name" class="block text-xs font-medium text-gray-700 mb-1">Store Name</label>
              <input id="store_name" v-model="form.store_name" type="text" required placeholder="Store name" class="block w-full rounded-lg bg-white px-3 py-2 text-sm text-gray-900 ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-indigo-600" />
              <p v-if="errors.store_name" class="mt-1 text-xs text-red-600">{{ errors.store_name }}</p>
            </div>

            <div class="col-span-full">
              <label for="description" class="block text-xs font-medium text-gray-700 mb-1">Description</label>
              <textarea id="description" v-model="form.description" rows="3" placeholder="Describe the store..." class="block w-full rounded-lg bg-white px-3 py-2 text-sm text-gray-900 ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-indigo-600"></textarea>
              <p v-if="errors.description" class="mt-1 text-xs text-red-600">{{ errors.description }}</p>
            </div>

            <div class="sm:col-span-3">
              <label for="phone" class="block text-xs font-medium text-gray-700 mb-1">Phone</label>
              <input id="phone" v-model="form.phone" type="text" placeholder="+62..." class="block w-full rounded-lg bg-white px-3 py-2 text-sm text-gray-900 ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-indigo-600" />
              <p v-if="errors.phone" class="mt-1 text-xs text-red-600">{{ errors.phone }}</p>
            </div>
          </div>
        </div>
      </div>

      <!-- Address Card -->
      <div class="rounded-xl bg-white shadow-sm ring-1 ring-gray-900/5 mb-8">
        <div class="border-b border-gray-100 px-6 py-4">
          <h2 class="text-sm font-semibold text-gray-900">Address</h2>
          <p class="mt-0.5 text-xs text-gray-500">Merchant store location details.</p>
        </div>
        <div class="px-6 py-5">
          <div class="grid grid-cols-1 gap-x-6 gap-y-5 sm:grid-cols-6">
            <div class="col-span-full">
              <label for="address" class="block text-xs font-medium text-gray-700 mb-1">Street Address</label>
              <textarea id="address" v-model="form.address" rows="2" placeholder="Street address" class="block w-full rounded-lg bg-white px-3 py-2 text-sm text-gray-900 ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-indigo-600"></textarea>
              <p v-if="errors.address" class="mt-1 text-xs text-red-600">{{ errors.address }}</p>
            </div>

            <div class="sm:col-span-2">
              <label for="city" class="block text-xs font-medium text-gray-700 mb-1">City</label>
              <input id="city" v-model="form.city" type="text" class="block w-full rounded-lg bg-white px-3 py-2 text-sm text-gray-900 ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-indigo-600" />
              <p v-if="errors.city" class="mt-1 text-xs text-red-600">{{ errors.city }}</p>
            </div>

            <div class="sm:col-span-2">
              <label for="province" class="block text-xs font-medium text-gray-700 mb-1">Province</label>
              <input id="province" v-model="form.province" type="text" class="block w-full rounded-lg bg-white px-3 py-2 text-sm text-gray-900 ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-indigo-600" />
              <p v-if="errors.province" class="mt-1 text-xs text-red-600">{{ errors.province }}</p>
            </div>

            <div class="sm:col-span-2">
              <label for="postal_code" class="block text-xs font-medium text-gray-700 mb-1">Postal Code</label>
              <input id="postal_code" v-model="form.postal_code" type="text" class="block w-full rounded-lg bg-white px-3 py-2 text-sm text-gray-900 ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-indigo-600" />
              <p v-if="errors.postal_code" class="mt-1 text-xs text-red-600">{{ errors.postal_code }}</p>
            </div>
          </div>
        </div>
      </div>

      <!-- Actions -->
      <div class="flex items-center justify-end gap-x-3">
        <NuxtLink to="/merchant-profiles" class="rounded-lg px-3.5 py-2 text-sm font-semibold text-gray-700 hover:text-gray-900 transition-colors">Cancel</NuxtLink>
        <button type="submit" :disabled="submitting" class="rounded-lg bg-indigo-600 px-3.5 py-2 text-sm font-semibold text-white shadow-sm hover:bg-indigo-500 transition-colors disabled:opacity-50">
          {{ submitting ? 'Creating...' : 'Create Merchant' }}
        </button>
      </div>
    </form>
  </div>
</template>

<script setup lang="ts">
const router = useRouter()
const { createMerchantProfile } = useMerchantProfiles()

const form = reactive({
  store_name: '',
  description: '',
  phone: '',
  address: '',
  city: '',
  province: '',
  postal_code: '',
})

const errors = reactive<Record<string, string>>({})
const submitting = ref(false)

async function onSubmit() {
  submitting.value = true
  Object.keys(errors).forEach((k) => delete errors[k])

  try {
    const payload: any = { store_name: form.store_name }
    if (form.description) payload.description = form.description
    if (form.phone) payload.phone = form.phone
    if (form.address) payload.address = form.address
    if (form.city) payload.city = form.city
    if (form.province) payload.province = form.province
    if (form.postal_code) payload.postal_code = form.postal_code

    const profile = await createMerchantProfile(payload)
    router.push(`/merchant-profiles/${profile.id}`)
  } catch (e: any) {
    if (e.data?.errors) {
      for (const [field, msgs] of Object.entries(e.data.errors)) {
        errors[field] = Array.isArray(msgs) ? msgs[0] : (msgs as string)
      }
    } else {
      alert(e.data?.message || e.message || 'Failed to create merchant profile')
    }
  } finally {
    submitting.value = false
  }
}
</script>
