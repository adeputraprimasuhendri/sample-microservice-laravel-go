<template>
  <div class="px-4 sm:px-6 lg:px-8 py-8">
    <!-- Header -->
    <div class="sm:flex sm:items-start sm:justify-between mb-8">
      <div>
        <h1 class="text-xl font-semibold text-gray-900">Products</h1>
        <p class="mt-1 text-sm text-gray-500">A list of all products including name, SKU, merchant, category, pricing, stock and status.</p>
      </div>
      <div class="mt-4 sm:mt-0">
        <NuxtLink to="/products/create" class="inline-flex items-center gap-x-1.5 rounded-lg bg-indigo-600 px-3.5 py-2 text-sm font-semibold text-white shadow-sm hover:bg-indigo-500 transition-colors">
          <svg class="size-4" viewBox="0 0 20 20" fill="currentColor"><path d="M10.75 4.75a.75.75 0 0 0-1.5 0v4.5h-4.5a.75.75 0 0 0 0 1.5h4.5v4.5a.75.75 0 0 0 1.5 0v-4.5h4.5a.75.75 0 0 0 0-1.5h-4.5v-4.5Z" /></svg>
          Add product
        </NuxtLink>
      </div>
    </div>

    <!-- Filters Card -->
    <div class="rounded-xl bg-white shadow-sm ring-1 ring-gray-900/5 p-5 mb-6">
      <div class="flex gap-4 flex-wrap items-end">
        <div>
          <label class="block text-xs font-medium text-gray-500 mb-1">Search</label>
          <input v-model="filters.q" type="text" placeholder="Product name..." class="rounded-lg border-0 px-3 py-2 text-sm text-gray-900 ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-indigo-600">
        </div>
        <div>
          <label class="block text-xs font-medium text-gray-500 mb-1">Category</label>
          <select v-model="filters.category_id" class="rounded-lg border-0 px-3 py-2 text-sm text-gray-900 ring-1 ring-inset ring-gray-300 focus:ring-2 focus:ring-inset focus:ring-indigo-600">
            <option :value="undefined">All</option>
            <template v-if="tree">
              <CategorySelectOptions :nodes="tree" :depth="0" />
            </template>
          </select>
        </div>
        <div>
          <label class="block text-xs font-medium text-gray-500 mb-1">Merchant</label>
          <select v-model="filters.merchant_id" class="rounded-lg border-0 px-3 py-2 text-sm text-gray-900 ring-1 ring-inset ring-gray-300 focus:ring-2 focus:ring-inset focus:ring-indigo-600">
            <option :value="undefined">All</option>
            <option v-for="m in merchants" :key="m.id" :value="m.id">{{ m.store_name }}</option>
          </select>
        </div>
        <div>
          <label class="block text-xs font-medium text-gray-500 mb-1">Status</label>
          <select v-model="filters.is_active" class="rounded-lg border-0 px-3 py-2 text-sm text-gray-900 ring-1 ring-inset ring-gray-300 focus:ring-2 focus:ring-inset focus:ring-indigo-600">
            <option :value="undefined">All</option>
            <option :value="true">Active</option>
            <option :value="false">Inactive</option>
          </select>
        </div>
        <div>
          <label class="block text-xs font-medium text-gray-500 mb-1">Sort</label>
          <select v-model="filters.sort" class="rounded-lg border-0 px-3 py-2 text-sm text-gray-900 ring-1 ring-inset ring-gray-300 focus:ring-2 focus:ring-inset focus:ring-indigo-600">
            <option value="newest">Newest</option>
            <option value="oldest">Oldest</option>
            <option value="name">Name</option>
          </select>
        </div>
      </div>
    </div>

    <p v-if="status === 'pending'" class="text-sm text-gray-500">Loading...</p>
    <p v-else-if="error" class="text-sm text-red-600">Failed to load products: {{ error.message }}</p>

    <template v-else-if="result && result.data.length">
      <!-- Table Card -->
      <div class="rounded-xl bg-white shadow-sm ring-1 ring-gray-900/5">
        <div class="overflow-x-auto">
          <table class="min-w-full divide-y divide-gray-200">
            <thead class="bg-gray-50/50">
              <tr>
                <th scope="col" class="py-3 pr-3 pl-6 text-left text-xs font-semibold uppercase tracking-wider text-gray-500">Name</th>
                <th scope="col" class="px-3 py-3 text-left text-xs font-semibold uppercase tracking-wider text-gray-500">SKU</th>
                <th scope="col" class="px-3 py-3 text-left text-xs font-semibold uppercase tracking-wider text-gray-500">Merchant</th>
                <th scope="col" class="px-3 py-3 text-left text-xs font-semibold uppercase tracking-wider text-gray-500">Category</th>
                <th scope="col" class="px-3 py-3 text-left text-xs font-semibold uppercase tracking-wider text-gray-500">Prices</th>
                <th scope="col" class="px-3 py-3 text-right text-xs font-semibold uppercase tracking-wider text-gray-500">Stock</th>
                <th scope="col" class="px-3 py-3 text-center text-xs font-semibold uppercase tracking-wider text-gray-500">Status</th>
                <th scope="col" class="py-3 pr-6 pl-3"><span class="sr-only">Actions</span></th>
              </tr>
            </thead>
            <tbody class="divide-y divide-gray-100">
              <tr v-for="product in result.data" :key="product.id" class="hover:bg-gray-50/50 transition-colors">
                <td class="py-3.5 pr-3 pl-6 text-sm font-medium whitespace-nowrap text-gray-900">
                  <NuxtLink :to="`/products/${product.id}`" class="text-indigo-600 hover:text-indigo-500">{{ product.name }}</NuxtLink>
                </td>
                <td class="px-3 py-3.5 text-sm whitespace-nowrap text-gray-500 font-mono">{{ product.sku }}</td>
                <td class="px-3 py-3.5 text-sm whitespace-nowrap text-gray-500">
                  <NuxtLink :to="`/merchant-profiles/${product.merchant_id}`" class="text-indigo-600 hover:text-indigo-500">
                    {{ merchantMap[product.merchant_id] || product.merchant_id }}
                  </NuxtLink>
                </td>
                <td class="px-3 py-3.5 text-sm whitespace-nowrap text-gray-500">
                  <NuxtLink v-if="product.category" :to="`/categories/${product.category.id}`" class="text-indigo-600 hover:text-indigo-500">
                    {{ product.category.name }}
                  </NuxtLink>
                </td>
                <td class="px-3 py-3.5 text-sm whitespace-nowrap text-gray-500">
                  <template v-if="product.prices && product.prices.length">
                    <span v-for="(p, i) in product.prices" :key="p.id">
                      <span class="inline-flex items-center rounded-md bg-blue-50 px-1.5 py-0.5 text-xs font-medium text-blue-700 ring-1 ring-inset ring-blue-700/10">{{ p.price_type }}</span>
                      <span class="ml-1 font-semibold tabular-nums">{{ p.amount }}</span>
                      <span class="text-gray-400 ml-0.5">{{ p.currency }}</span>
                      <span v-if="i < product.prices.length - 1" class="mx-1.5 text-gray-300">·</span>
                    </span>
                  </template>
                  <span v-else class="text-gray-400">No prices</span>
                </td>
                <td class="px-3 py-3.5 text-sm whitespace-nowrap text-gray-900 text-right font-semibold tabular-nums">{{ product.stock_quantity }}</td>
                <td class="px-3 py-3.5 text-sm whitespace-nowrap text-center">
                  <span class="inline-flex items-center gap-x-1.5 rounded-full px-2.5 py-0.5 text-xs font-medium" :class="product.is_active ? 'bg-emerald-50 text-emerald-700 ring-1 ring-emerald-600/20' : 'bg-red-50 text-red-700 ring-1 ring-red-600/20'">
                    <svg class="size-1.5 fill-current" :class="product.is_active ? 'text-emerald-500' : 'text-red-500'" viewBox="0 0 6 6" aria-hidden="true"><circle cx="3" cy="3" r="3" /></svg>
                    {{ product.is_active ? 'Active' : 'Inactive' }}
                  </span>
                </td>
                <td class="py-3.5 pr-6 pl-3 text-right text-sm whitespace-nowrap">
                  <NuxtLink :to="`/products/${product.id}/edit`" class="text-xs font-semibold text-indigo-600 hover:text-indigo-500">Edit</NuxtLink>
                  <span class="mx-2 text-gray-200">|</span>
                  <button type="button" class="text-xs font-semibold text-red-600 hover:text-red-500 cursor-pointer" @click="onDelete(product.id)">Delete</button>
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
            <button :disabled="filters.page <= 1" class="rounded-lg bg-white px-3.5 py-2 text-sm font-semibold text-gray-700 shadow-sm ring-1 ring-inset ring-gray-300 hover:bg-gray-50 disabled:opacity-50 transition-colors" @click="filters.page = filters.page! - 1">Previous</button>
            <button :disabled="filters.page >= result.last_page" class="rounded-lg bg-white px-3.5 py-2 text-sm font-semibold text-gray-700 shadow-sm ring-1 ring-inset ring-gray-300 hover:bg-gray-50 disabled:opacity-50 transition-colors" @click="filters.page = filters.page! + 1">Next</button>
          </div>
        </div>
      </div>
    </template>

    <!-- Empty State -->
    <div v-else class="rounded-xl bg-white shadow-sm ring-1 ring-gray-900/5 px-6 py-16 text-center">
      <svg class="mx-auto size-12 text-gray-300" viewBox="0 0 20 20" fill="currentColor"><path d="M1 4.75C1 3.784 1.784 3 2.75 3h14.5c.966 0 1.75.784 1.75 1.75v10.515a1.75 1.75 0 0 1-1.75 1.75h-1.5c-.078 0-.155-.005-.23-.015H4.48c-.075.01-.152.015-.23.015h-1.5A1.75 1.75 0 0 1 1 15.265V4.75Zm2.5 7.5v2.515c0 .138.112.25.25.25h1a.25.25 0 0 0 .25-.25V12.25H3.5Zm12 2.765V12.25H15v2.765a.25.25 0 0 0 .25.25h1a.25.25 0 0 0 .25-.25ZM15 10.75h1.5V8H15v2.75Zm0-4.25h1.5V4.75a.25.25 0 0 0-.25-.25h-1a.25.25 0 0 0-.25.25V6.5ZM3.5 6.5V4.75a.25.25 0 0 1 .25-.25h1a.25.25 0 0 1 .25.25V6.5H3.5ZM3.5 8v2.75H5V8H3.5Zm3-3.5v11h8.5v-11h-8.5Z" /></svg>
      <p class="mt-3 text-sm font-medium text-gray-900">No products found</p>
      <p class="mt-1 text-xs text-gray-500">Get started by creating a new product.</p>
    </div>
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
