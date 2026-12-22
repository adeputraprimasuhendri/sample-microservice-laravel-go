<template>
  <div>
    <p v-if="prodStatus === 'pending'">Loading...</p>
    <p v-else-if="prodError">Failed to load product: {{ prodError.message }}</p>

    <template v-else-if="product">
      <h1>Edit: {{ product.name }}</h1>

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
            {{ submitting ? 'Saving...' : 'Save Changes' }}
          </button>
          <NuxtLink :to="`/products/${product.id}`">Cancel</NuxtLink>
        </div>
      </form>
    </template>
  </div>
</template>

<script setup lang="ts">
const route = useRoute()
const router = useRouter()
const { getProduct, updateProduct } = useProducts()
const { getTree } = useCategories()
const { getMerchantProfiles } = useMerchantProfiles()

const id = Number(route.params.id)
const { data: product, error: prodError, status: prodStatus } = await getProduct(id)
const { data: tree } = await getTree()
const { data: merchantResult } = await getMerchantProfiles()
const merchants = computed(() => merchantResult.value?.data ?? [])

const form = reactive({
  merchant_id: product.value?.merchant_id ?? null,
  category_id: product.value?.category_id ?? null,
  name: product.value?.name ?? '',
  slug: product.value?.slug ?? '',
  sku: product.value?.sku ?? '',
  description: product.value?.description ?? '',
  stock_quantity: product.value?.stock_quantity ?? 0,
  is_active: product.value?.is_active ?? true,
})

const errors = reactive<Record<string, string>>({})
const submitting = ref(false)

async function onSubmit() {
  submitting.value = true
  Object.keys(errors).forEach((k) => delete errors[k])

  try {
    const payload: Record<string, any> = {}
    if (form.merchant_id !== product.value?.merchant_id) payload.merchant_id = form.merchant_id
    if (form.category_id !== product.value?.category_id) payload.category_id = form.category_id
    if (form.name !== product.value?.name) payload.name = form.name
    if (form.slug !== product.value?.slug) payload.slug = form.slug
    if (form.sku !== product.value?.sku) payload.sku = form.sku
    if ((form.description || null) !== product.value?.description) payload.description = form.description || null
    if (form.stock_quantity !== product.value?.stock_quantity) payload.stock_quantity = form.stock_quantity
    if (form.is_active !== product.value?.is_active) payload.is_active = form.is_active

    if (Object.keys(payload).length === 0) {
      router.push(`/products/${id}`)
      return
    }

    await updateProduct(id, payload)
    router.push(`/products/${id}`)
  } catch (e: any) {
    if (e.data?.errors) {
      for (const [field, msgs] of Object.entries(e.data.errors)) {
        errors[field] = Array.isArray(msgs) ? msgs[0] : (msgs as string)
      }
    } else {
      alert(e.data?.message || e.message || 'Failed to update product')
    }
  } finally {
    submitting.value = false
  }
}
</script>
