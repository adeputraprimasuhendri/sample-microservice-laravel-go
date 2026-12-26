<template>
  <div class="bg-white">
    <div class="mx-auto max-w-2xl px-4 py-16 sm:px-6 sm:py-24 lg:max-w-7xl lg:px-8">
      <h2 class="text-2xl font-bold tracking-tight text-gray-900">Products</h2>

      <!-- Filters -->
      <div class="mt-6 flex flex-wrap gap-4 items-end">
        <div>
          <label class="block text-xs font-medium text-gray-500 mb-1">Search</label>
          <input v-model="filters.q" type="text" placeholder="Search products..." class="rounded-lg border-0 px-3 py-2 text-sm text-gray-900 ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-indigo-600">
        </div>
        <div>
          <label class="block text-xs font-medium text-gray-500 mb-1">Category</label>
          <select v-model="filters.category_id" class="rounded-lg border-0 px-3 py-2 text-sm text-gray-900 ring-1 ring-inset ring-gray-300 focus:ring-2 focus:ring-inset focus:ring-indigo-600">
            <option :value="undefined">All Categories</option>
            <template v-if="categories">
              <option v-for="cat in flatCategories" :key="cat.id" :value="cat.id">
                {{ cat.prefix }}{{ cat.name }}
              </option>
            </template>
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

      <!-- Loading -->
      <p v-if="status === 'pending'" class="mt-8 text-sm text-gray-500">Loading products...</p>

      <!-- Error -->
      <p v-else-if="error" class="mt-8 text-sm text-red-600">Failed to load products.</p>

      <!-- Product Grid -->
      <div v-else-if="result && result.data.length" class="mt-8 grid grid-cols-1 gap-y-4 sm:grid-cols-2 sm:gap-x-6 sm:gap-y-10 lg:grid-cols-3 lg:gap-x-8">
        <NuxtLink v-for="product in result.data" :key="product.id" :to="`/p/${product.id}`" class="group relative flex flex-col overflow-hidden rounded-lg border border-gray-200 bg-white">
          <!-- Image -->
          <div class="flex aspect-square w-full items-center justify-center bg-gray-100 transition-opacity group-hover:opacity-75">
            <img v-if="productImages[product.id]" :src="productImages[product.id]" :alt="product.name" loading="lazy" class="size-full object-cover">
            <span v-else class="text-6xl font-bold text-gray-300 uppercase">{{ product.name.charAt(0) }}</span>
          </div>

          <!-- Details -->
          <div class="flex flex-1 flex-col space-y-2 p-4">
            <h3 class="text-sm font-medium text-gray-900">{{ product.name }}</h3>
            <p v-if="product.description" class="line-clamp-2 text-sm text-gray-500">{{ product.description }}</p>
            <div class="flex flex-1 flex-col justify-end">
              <p v-if="product.category" class="text-sm text-gray-500 italic">{{ product.category.name }}</p>
              <p v-if="product.prices && product.prices.length" class="text-base font-medium text-gray-900">
                {{ formatPrice(product.prices[0].amount, product.prices[0].currency) }}
              </p>
            </div>
          </div>
        </NuxtLink>
      </div>

      <!-- Empty State -->
      <div v-else class="mt-8 text-center py-12">
        <p class="text-sm font-medium text-gray-900">No products found</p>
        <p class="mt-1 text-xs text-gray-500">Try adjusting your search or filters.</p>
      </div>

      <!-- Pagination -->
      <div v-if="result && result.last_page > 1" class="mt-8 flex items-center justify-between border-t border-gray-200 pt-6">
        <div class="text-sm text-gray-500">
          Page <span class="font-medium text-gray-900">{{ result.current_page }}</span> of <span class="font-medium text-gray-900">{{ result.last_page }}</span>
        </div>
        <div class="flex gap-x-3">
          <button :disabled="filters.page! <= 1" class="rounded-lg bg-white px-3.5 py-2 text-sm font-semibold text-gray-700 shadow-sm ring-1 ring-inset ring-gray-300 hover:bg-gray-50 disabled:opacity-50" @click="filters.page = filters.page! - 1">Previous</button>
          <button :disabled="filters.page! >= result.last_page" class="rounded-lg bg-white px-3.5 py-2 text-sm font-semibold text-gray-700 shadow-sm ring-1 ring-inset ring-gray-300 hover:bg-gray-50 disabled:opacity-50" @click="filters.page = filters.page! + 1">Next</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import type { PublicProductParams } from '~/composables/usePublicCatalog'
import type { TreeNode } from '~/composables/useCategories'
import type { MediaFile } from '~/composables/useMedia'

const { getProducts, getCategoryTree } = usePublicCatalog()
const { getPublicContentUrl } = useMedia()
const { media } = useApiBase()
const { data: categories } = await getCategoryTree()

const filters = reactive<PublicProductParams>({
  q: '',
  category_id: undefined,
  sort: 'newest',
  page: 1,
})

watch([() => filters.q, () => filters.category_id, () => filters.sort], () => {
  filters.page = 1
})

const { data: result, error, status } = await getProducts(filters)

const productImages = ref<Record<number, string>>({})

async function loadProductImages() {
  if (!result.value?.data.length) return
  for (const product of result.value.data) {
    if (productImages.value[product.id]) continue
    try {
      const res = await $fetch<{ data: MediaFile[] }>(`${media}/public/files`, {
        params: { entity_type: 'product', entity_id: product.id, sort: 'sort_order' },
      })
      if (res.data.length) {
        productImages.value[product.id] = getPublicContentUrl(res.data[0].id)
      }
    } catch { /* skip */ }
  }
}

watch(result, () => loadProductImages(), { immediate: true })

// 32 + USD -> "$32", 32.5 + USD -> "$32.50"
function formatPrice(amount: number | string, currency: string): string {
  const value = Number(amount)
  try {
    return new Intl.NumberFormat('en-US', {
      style: 'currency',
      currency,
      currencyDisplay: 'narrowSymbol',
      minimumFractionDigits: Number.isInteger(value) ? 0 : 2,
    }).format(value)
  } catch {
    return `${currency} ${amount}`
  }
}

interface FlatCategory {
  id: number
  name: string
  prefix: string
}

function flattenTree(nodes: TreeNode[], depth: number): FlatCategory[] {
  const items: FlatCategory[] = []
  for (const node of nodes) {
    items.push({ id: node.id, name: node.name, prefix: '\u00A0\u00A0'.repeat(depth) })
    if (node.children && node.children.length) {
      items.push(...flattenTree(node.children, depth + 1))
    }
  }
  return items
}

const flatCategories = computed(() => {
  if (!categories.value) return []
  return flattenTree(categories.value, 0)
})
</script>