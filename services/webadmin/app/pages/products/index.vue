<template>
  <div>
    <div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 1rem;">
      <h1>Products</h1>
      <NuxtLink to="/products/create">+ New Product</NuxtLink>
    </div>

    <!-- Filters -->
    <div style="display: flex; gap: 1rem; flex-wrap: wrap; margin-bottom: 1rem; padding: 1rem; border: 1px solid #ddd;">
      <div>
        <label>Search</label><br>
        <input v-model="filters.q" type="text" placeholder="Product name..." style="padding: 0.5rem;">
      </div>
      <div>
        <label>Category</label><br>
        <select v-model="filters.category_id" style="padding: 0.5rem;">
          <option :value="undefined">All</option>
          <template v-if="tree">
            <CategorySelectOptions :nodes="tree" :depth="0" />
          </template>
        </select>
      </div>
      <div>
        <label>Merchant</label><br>
        <select v-model="filters.merchant_id" style="padding: 0.5rem;">
          <option :value="undefined">All</option>
          <option v-for="m in merchants" :key="m.id" :value="m.id">{{ m.store_name }}</option>
        </select>
      </div>
      <div>
        <label>Status</label><br>
        <select v-model="filters.is_active" style="padding: 0.5rem;">
          <option :value="undefined">All</option>
          <option :value="true">Active</option>
          <option :value="false">Inactive</option>
        </select>
      </div>
      <div>
        <label>Sort</label><br>
        <select v-model="filters.sort" style="padding: 0.5rem;">
          <option value="newest">Newest</option>
          <option value="oldest">Oldest</option>
          <option value="name">Name</option>
        </select>
      </div>
    </div>

    <p v-if="status === 'pending'">Loading...</p>
    <p v-else-if="error">Failed to load products: {{ error.message }}</p>

    <template v-else-if="result && result.data.length">
      <table style="width: 100%; border-collapse: collapse;">
        <thead>
          <tr>
            <th style="text-align: left; padding: 0.5rem; border-bottom: 2px solid #ddd;">Name</th>
            <th style="text-align: left; padding: 0.5rem; border-bottom: 2px solid #ddd;">SKU</th>
            <th style="text-align: left; padding: 0.5rem; border-bottom: 2px solid #ddd;">Merchant</th>
            <th style="text-align: left; padding: 0.5rem; border-bottom: 2px solid #ddd;">Category</th>
            <th style="text-align: left; padding: 0.5rem; border-bottom: 2px solid #ddd;">Prices</th>
            <th style="text-align: right; padding: 0.5rem; border-bottom: 2px solid #ddd;">Stock</th>
            <th style="text-align: center; padding: 0.5rem; border-bottom: 2px solid #ddd;">Active</th>
            <th style="text-align: right; padding: 0.5rem; border-bottom: 2px solid #ddd;">Actions</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="product in result.data" :key="product.id">
            <td style="padding: 0.5rem; border-bottom: 1px solid #eee;">
              <NuxtLink :to="`/products/${product.id}`">{{ product.name }}</NuxtLink>
            </td>
            <td style="padding: 0.5rem; border-bottom: 1px solid #eee; color: #666;">{{ product.sku }}</td>
            <td style="padding: 0.5rem; border-bottom: 1px solid #eee;">
              <NuxtLink :to="`/merchant-profiles/${product.merchant_id}`">
                {{ merchantMap[product.merchant_id] || product.merchant_id }}
              </NuxtLink>
            </td>
            <td style="padding: 0.5rem; border-bottom: 1px solid #eee;">
              <NuxtLink v-if="product.category" :to="`/categories/${product.category.id}`">
                {{ product.category.name }}
              </NuxtLink>
            </td>
            <td style="padding: 0.5rem; border-bottom: 1px solid #eee;">
              <template v-if="product.prices && product.prices.length">
                <span v-for="(p, i) in product.prices" :key="p.id">
                  <span style="color: #666;">{{ p.price_type }}:</span> {{ p.amount }} {{ p.currency }}<span v-if="i < product.prices.length - 1">, </span>
                </span>
              </template>
              <span v-else style="color: #999;">No prices</span>
            </td>
            <td style="padding: 0.5rem; border-bottom: 1px solid #eee; text-align: right;">{{ product.stock_quantity }}</td>
            <td style="padding: 0.5rem; border-bottom: 1px solid #eee; text-align: center;">
              {{ product.is_active ? 'Yes' : 'No' }}
            </td>
            <td style="padding: 0.5rem; border-bottom: 1px solid #eee; text-align: right;">
              <NuxtLink :to="`/products/${product.id}/edit`">Edit</NuxtLink>
              &nbsp;
              <button type="button" style="cursor: pointer;" @click="onDelete(product.id)">Delete</button>
            </td>
          </tr>
        </tbody>
      </table>

      <!-- Pagination -->
      <div v-if="result.last_page > 1" style="display: flex; gap: 0.5rem; margin-top: 1rem; align-items: center;">
        <button :disabled="filters.page <= 1" @click="filters.page = filters.page! - 1">Previous</button>
        <span>Page {{ result.current_page }} of {{ result.last_page }} ({{ result.total }} total)</span>
        <button :disabled="filters.page >= result.last_page" @click="filters.page = filters.page! + 1">Next</button>
      </div>
    </template>

    <p v-else>No products found.</p>
  </div>
</template>

<script setup lang="ts">
import type { ProductIndexParams } from '~/composables/useProducts'

const { getProducts, deleteProduct } = useProducts()
const { getTree } = useCategories()
const { getMerchantProfiles } = useMerchantProfiles()
const { data: tree } = await getTree()
const { data: merchantResult } = await getMerchantProfiles()

const merchants = computed(() => merchantResult.value?.data ?? [])

const merchantMap = computed(() => {
  const map: Record<number, string> = {}
  for (const m of merchants.value) {
    map[m.id] = m.store_name
  }
  return map
})

const filters = reactive<ProductIndexParams>({
  q: '',
  merchant_id: undefined,
  category_id: undefined,
  is_active: undefined,
  sort: 'newest',
  page: 1,
})

// Reset page when filters change
watch([() => filters.q, () => filters.merchant_id, () => filters.category_id, () => filters.is_active, () => filters.sort], () => {
  filters.page = 1
})

const { data: result, error, status, refresh } = await getProducts(filters)

async function onDelete(id: number) {
  if (!confirm('Are you sure you want to delete this product?')) return
  try {
    await deleteProduct(id)
    await refresh()
  } catch (e: any) {
    alert(e.data?.message || e.message || 'Failed to delete product')
  }
}
</script>
