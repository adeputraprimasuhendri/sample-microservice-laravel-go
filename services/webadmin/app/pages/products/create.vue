<template>
  <div>
    <h1>New Product</h1>

    <form @submit.prevent="onSubmit">
      <div style="margin-bottom: 1rem;">
        <label>Merchant</label><br>
        <select v-model="form.merchant_id" required style="width: 100%; padding: 0.5rem;">
          <option :value="null" disabled>-- Select merchant --</option>
          <option v-for="m in merchants" :key="m.id" :value="m.id">{{ m.store_name }}</option>
        </select>
        <p v-if="errors.merchant_id" style="color: red; margin: 0.25rem 0 0;">{{ errors.merchant_id }}</p>
      </div>

      <div style="margin-bottom: 1rem;">
        <label>Category</label><br>
        <select v-model="form.category_id" required style="width: 100%; padding: 0.5rem;">
          <option :value="null" disabled>-- Select category --</option>
          <template v-if="tree">
            <CategorySelectOptions :nodes="tree" :depth="0" />
          </template>
        </select>
        <p v-if="errors.category_id" style="color: red; margin: 0.25rem 0 0;">{{ errors.category_id }}</p>
      </div>

      <div style="margin-bottom: 1rem;">
        <label>Name</label><br>
        <input v-model="form.name" type="text" required style="width: 100%; padding: 0.5rem;">
        <p v-if="errors.name" style="color: red; margin: 0.25rem 0 0;">{{ errors.name }}</p>
      </div>

      <div style="margin-bottom: 1rem;">
        <label>Slug</label><br>
        <input v-model="form.slug" type="text" required style="width: 100%; padding: 0.5rem;">
        <p v-if="errors.slug" style="color: red; margin: 0.25rem 0 0;">{{ errors.slug }}</p>
      </div>

      <div style="margin-bottom: 1rem;">
        <label>SKU</label><br>
        <input v-model="form.sku" type="text" required style="width: 100%; padding: 0.5rem;">
        <p v-if="errors.sku" style="color: red; margin: 0.25rem 0 0;">{{ errors.sku }}</p>
      </div>

      <div style="margin-bottom: 1rem;">
        <label>Description</label><br>
        <textarea v-model="form.description" rows="4" style="width: 100%; padding: 0.5rem;"></textarea>
        <p v-if="errors.description" style="color: red; margin: 0.25rem 0 0;">{{ errors.description }}</p>
      </div>

      <div style="margin-bottom: 1rem;">
        <label>Stock Quantity</label><br>
        <input v-model.number="form.stock_quantity" type="number" min="0" style="width: 100%; padding: 0.5rem;">
      </div>

      <div style="margin-bottom: 1rem;">
        <label>
          <input v-model="form.is_active" type="checkbox">
          Active
        </label>
      </div>

      <div style="display: flex; gap: 1rem;">
        <button type="submit" :disabled="submitting">
          {{ submitting ? 'Creating...' : 'Create Product' }}
        </button>
        <NuxtLink to="/products">Cancel</NuxtLink>
      </div>
    </form>
  </div>
</template>

<script setup lang="ts">
const router = useRouter()
const { createProduct } = useProducts()
const { getTree } = useCategories()
const { getMerchantProfiles } = useMerchantProfiles()
const { data: tree } = await getTree()
const { data: merchantResult } = await getMerchantProfiles()
const merchants = computed(() => merchantResult.value?.data ?? [])

const form = reactive({
  merchant_id: null as number | null,
  category_id: null as number | null,
  name: '',
  slug: '',
  sku: '',
  description: '',
  stock_quantity: 0,
  is_active: true,
})

const errors = reactive<Record<string, string>>({})
const submitting = ref(false)

watch(() => form.name, (name) => {
  form.slug = name
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, '-')
    .replace(/^-|-$/g, '')
})

async function onSubmit() {
  submitting.value = true
  Object.keys(errors).forEach((k) => delete errors[k])

  try {
    const payload: any = {
      merchant_id: form.merchant_id,
      category_id: form.category_id,
      name: form.name,
      slug: form.slug,
      sku: form.sku,
    }
    if (form.description) payload.description = form.description
    if (form.stock_quantity) payload.stock_quantity = form.stock_quantity
    payload.is_active = form.is_active

    const product = await createProduct(payload)
    router.push(`/products/${product.id}`)
  } catch (e: any) {
    if (e.data?.errors) {
      for (const [field, msgs] of Object.entries(e.data.errors)) {
        errors[field] = Array.isArray(msgs) ? msgs[0] : (msgs as string)
      }
    } else {
      alert(e.data?.message || e.message || 'Failed to create product')
    }
  } finally {
    submitting.value = false
  }
}
</script>
