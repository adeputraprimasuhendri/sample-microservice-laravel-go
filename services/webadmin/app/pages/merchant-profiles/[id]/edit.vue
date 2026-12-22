<template>
  <div>
    <p v-if="profStatus === 'pending'">Loading...</p>
    <p v-else-if="profError">Failed to load merchant profile: {{ profError.message }}</p>

    <template v-else-if="profile">
      <h1>Edit: {{ profile.store_name }}</h1>

      <form @submit.prevent="onSubmit">
        <div style="margin-bottom: 1rem;">
          <label>Store Name</label><br>
          <input v-model="form.store_name" type="text" required style="width: 100%; padding: 0.5rem;">
          <p v-if="errors.store_name" style="color: red; margin: 0.25rem 0 0;">{{ errors.store_name }}</p>
        </div>

        <div style="margin-bottom: 1rem;">
          <label>Description</label><br>
          <textarea v-model="form.description" rows="3" style="width: 100%; padding: 0.5rem;"></textarea>
          <p v-if="errors.description" style="color: red; margin: 0.25rem 0 0;">{{ errors.description }}</p>
        </div>

        <div style="margin-bottom: 1rem;">
          <label>Phone</label><br>
          <input v-model="form.phone" type="text" style="width: 100%; padding: 0.5rem;">
          <p v-if="errors.phone" style="color: red; margin: 0.25rem 0 0;">{{ errors.phone }}</p>
        </div>

        <div style="margin-bottom: 1rem;">
          <label>Address</label><br>
          <textarea v-model="form.address" rows="2" style="width: 100%; padding: 0.5rem;"></textarea>
          <p v-if="errors.address" style="color: red; margin: 0.25rem 0 0;">{{ errors.address }}</p>
        </div>

        <div style="display: flex; gap: 1rem; margin-bottom: 1rem;">
          <div style="flex: 1;">
            <label>City</label><br>
            <input v-model="form.city" type="text" style="width: 100%; padding: 0.5rem;">
            <p v-if="errors.city" style="color: red; margin: 0.25rem 0 0;">{{ errors.city }}</p>
          </div>
          <div style="flex: 1;">
            <label>Province</label><br>
            <input v-model="form.province" type="text" style="width: 100%; padding: 0.5rem;">
            <p v-if="errors.province" style="color: red; margin: 0.25rem 0 0;">{{ errors.province }}</p>
          </div>
          <div style="flex: 1;">
            <label>Postal Code</label><br>
            <input v-model="form.postal_code" type="text" style="width: 100%; padding: 0.5rem;">
            <p v-if="errors.postal_code" style="color: red; margin: 0.25rem 0 0;">{{ errors.postal_code }}</p>
          </div>
        </div>

        <div style="display: flex; gap: 1rem;">
          <button type="submit" :disabled="submitting">
            {{ submitting ? 'Saving...' : 'Save Changes' }}
          </button>
          <NuxtLink :to="`/merchant-profiles/${profile.id}`">Cancel</NuxtLink>
        </div>
      </form>
    </template>
  </div>
</template>

<script setup lang="ts">
const route = useRoute()
const router = useRouter()
const { getMerchantProfile, updateMerchantProfile } = useMerchantProfiles()

const id = Number(route.params.id)
const { data: profile, error: profError, status: profStatus } = await getMerchantProfile(id)

const form = reactive({
  store_name: profile.value?.store_name ?? '',
  description: profile.value?.description ?? '',
  phone: profile.value?.phone ?? '',
  address: profile.value?.address ?? '',
  city: profile.value?.city ?? '',
  province: profile.value?.province ?? '',
  postal_code: profile.value?.postal_code ?? '',
})

const errors = reactive<Record<string, string>>({})
const submitting = ref(false)

async function onSubmit() {
  submitting.value = true
  Object.keys(errors).forEach((k) => delete errors[k])

  try {
    const payload: Record<string, any> = {}
    if (form.store_name !== profile.value?.store_name) payload.store_name = form.store_name
    if ((form.description || null) !== profile.value?.description) payload.description = form.description || null
    if ((form.phone || null) !== profile.value?.phone) payload.phone = form.phone || null
    if ((form.address || null) !== profile.value?.address) payload.address = form.address || null
    if ((form.city || null) !== profile.value?.city) payload.city = form.city || null
    if ((form.province || null) !== profile.value?.province) payload.province = form.province || null
    if ((form.postal_code || null) !== profile.value?.postal_code) payload.postal_code = form.postal_code || null

    if (Object.keys(payload).length === 0) {
      router.push(`/merchant-profiles/${id}`)
      return
    }

    await updateMerchantProfile(id, payload)
    router.push(`/merchant-profiles/${id}`)
  } catch (e: any) {
    if (e.data?.errors) {
      for (const [field, msgs] of Object.entries(e.data.errors)) {
        errors[field] = Array.isArray(msgs) ? msgs[0] : (msgs as string)
      }
    } else {
      alert(e.data?.message || e.message || 'Failed to update merchant profile')
    }
  } finally {
    submitting.value = false
  }
}
</script>
