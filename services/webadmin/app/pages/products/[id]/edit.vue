<template>
  <div class="px-4 sm:px-6 lg:px-8 py-8">
    <p v-if="prodStatus === 'pending'" class="text-sm text-gray-500">Loading...</p>
    <p v-else-if="prodError" class="text-sm text-red-600">Failed to load product: {{ prodError.message }}</p>

    <template v-else-if="product">
      <!-- Breadcrumb -->
      <nav class="mb-6">
        <ol class="flex items-center gap-x-2 text-sm text-gray-500">
          <li><NuxtLink to="/products" class="hover:text-gray-700">Products</NuxtLink></li>
          <li><svg class="size-4 shrink-0 text-gray-400" viewBox="0 0 20 20" fill="currentColor"><path fill-rule="evenodd" d="M8.22 5.22a.75.75 0 0 1 1.06 0l4.25 4.25a.75.75 0 0 1 0 1.06l-4.25 4.25a.75.75 0 0 1-1.06-1.06L11.94 10 8.22 6.28a.75.75 0 0 1 0-1.06Z" clip-rule="evenodd" /></svg></li>
          <li><NuxtLink :to="`/products/${product.id}`" class="hover:text-gray-700">{{ product.name }}</NuxtLink></li>
          <li><svg class="size-4 shrink-0 text-gray-400" viewBox="0 0 20 20" fill="currentColor"><path fill-rule="evenodd" d="M8.22 5.22a.75.75 0 0 1 1.06 0l4.25 4.25a.75.75 0 0 1 0 1.06l-4.25 4.25a.75.75 0 0 1-1.06-1.06L11.94 10 8.22 6.28a.75.75 0 0 1 0-1.06Z" clip-rule="evenodd" /></svg></li>
          <li class="text-gray-900 font-medium">Edit</li>
        </ol>
      </nav>

      <form @submit.prevent="onSubmit">
        <!-- Product Information Card -->
        <div class="rounded-xl bg-white shadow-sm ring-1 ring-gray-900/5 mb-8">
          <div class="border-b border-gray-100 px-6 py-4">
            <h2 class="text-sm font-semibold text-gray-900">Edit: {{ product.name }}</h2>
            <p class="mt-0.5 text-xs text-gray-500">Update product details.</p>
          </div>
          <div class="px-6 py-5">
            <div class="grid grid-cols-1 gap-x-6 gap-y-5 sm:grid-cols-6">
              <div class="sm:col-span-3">
                <label for="merchant" class="block text-xs font-medium text-gray-700 mb-1">Merchant</label>
                <div class="grid grid-cols-1">
                  <select id="merchant" v-model="form.merchant_id" required class="col-start-1 row-start-1 w-full appearance-none rounded-lg bg-white py-2 pr-8 pl-3 text-sm text-gray-900 ring-1 ring-inset ring-gray-300 focus:ring-2 focus:ring-inset focus:ring-indigo-600">
                    <option :value="null" disabled>-- Select merchant --</option>
                    <option v-for="m in merchants" :key="m.id" :value="m.id">{{ m.store_name }}</option>
                  </select>
                  <svg viewBox="0 0 16 16" fill="currentColor" aria-hidden="true" class="pointer-events-none col-start-1 row-start-1 mr-2 size-5 self-center justify-self-end text-gray-500 sm:size-4"><path d="M4.22 6.22a.75.75 0 0 1 1.06 0L8 8.94l2.72-2.72a.75.75 0 1 1 1.06 1.06l-3.25 3.25a.75.75 0 0 1-1.06 0L4.22 7.28a.75.75 0 0 1 0-1.06Z" clip-rule="evenodd" fill-rule="evenodd" /></svg>
                </div>
                <p v-if="errors.merchant_id" class="mt-1 text-xs text-red-600">{{ errors.merchant_id }}</p>
              </div>

              <div class="sm:col-span-3">
                <label for="category" class="block text-xs font-medium text-gray-700 mb-1">Category</label>
                <div class="grid grid-cols-1">
                  <select id="category" v-model="form.category_id" required class="col-start-1 row-start-1 w-full appearance-none rounded-lg bg-white py-2 pr-8 pl-3 text-sm text-gray-900 ring-1 ring-inset ring-gray-300 focus:ring-2 focus:ring-inset focus:ring-indigo-600">
                    <option :value="null" disabled>-- Select category --</option>
                    <template v-if="tree">
                      <CategorySelectOptions :nodes="tree" :depth="0" />
                    </template>
                  </select>
                  <svg viewBox="0 0 16 16" fill="currentColor" aria-hidden="true" class="pointer-events-none col-start-1 row-start-1 mr-2 size-5 self-center justify-self-end text-gray-500 sm:size-4"><path d="M4.22 6.22a.75.75 0 0 1 1.06 0L8 8.94l2.72-2.72a.75.75 0 1 1 1.06 1.06l-3.25 3.25a.75.75 0 0 1-1.06 0L4.22 7.28a.75.75 0 0 1 0-1.06Z" clip-rule="evenodd" fill-rule="evenodd" /></svg>
                </div>
                <p v-if="errors.category_id" class="mt-1 text-xs text-red-600">{{ errors.category_id }}</p>
              </div>

              <div class="sm:col-span-4">
                <label for="name" class="block text-xs font-medium text-gray-700 mb-1">Name</label>
                <input id="name" v-model="form.name" type="text" required class="block w-full rounded-lg bg-white px-3 py-2 text-sm text-gray-900 ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-indigo-600" />
                <p v-if="errors.name" class="mt-1 text-xs text-red-600">{{ errors.name }}</p>
              </div>

              <div class="sm:col-span-4">
                <label for="slug" class="block text-xs font-medium text-gray-700 mb-1">Slug</label>
                <div class="flex items-center rounded-lg ring-1 ring-inset ring-gray-300 focus-within:ring-2 focus-within:ring-inset focus-within:ring-indigo-600">
                  <div class="shrink-0 pl-3 text-sm text-gray-500 select-none">products/</div>
                  <input id="slug" v-model="form.slug" type="text" required class="block min-w-0 grow bg-transparent py-2 pr-3 pl-1 text-sm text-gray-900 placeholder:text-gray-400 focus:outline-none" />
                </div>
                <p v-if="errors.slug" class="mt-1 text-xs text-red-600">{{ errors.slug }}</p>
              </div>

              <div class="sm:col-span-3">
                <label for="sku" class="block text-xs font-medium text-gray-700 mb-1">SKU</label>
                <input id="sku" v-model="form.sku" type="text" required class="block w-full rounded-lg bg-white px-3 py-2 text-sm text-gray-900 ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-indigo-600" />
                <p v-if="errors.sku" class="mt-1 text-xs text-red-600">{{ errors.sku }}</p>
              </div>

              <div class="col-span-full">
                <label for="description" class="block text-xs font-medium text-gray-700 mb-1">Description</label>
                <textarea id="description" v-model="form.description" rows="4" class="block w-full rounded-lg bg-white px-3 py-2 text-sm text-gray-900 ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-indigo-600"></textarea>
                <p v-if="errors.description" class="mt-1 text-xs text-red-600">{{ errors.description }}</p>
              </div>
            </div>
          </div>
        </div>

        <!-- Stock & Status Card -->
        <div class="rounded-xl bg-white shadow-sm ring-1 ring-gray-900/5 mb-8">
          <div class="border-b border-gray-100 px-6 py-4">
            <h2 class="text-sm font-semibold text-gray-900">Stock & Status</h2>
            <p class="mt-0.5 text-xs text-gray-500">Configure inventory and visibility settings.</p>
          </div>
          <div class="px-6 py-5">
            <div class="grid grid-cols-1 gap-x-6 gap-y-5 sm:grid-cols-6">
              <div class="sm:col-span-3">
                <label for="stock_quantity" class="block text-xs font-medium text-gray-700 mb-1">Stock Quantity</label>
                <input id="stock_quantity" v-model.number="form.stock_quantity" type="number" min="0" class="block w-full rounded-lg bg-white px-3 py-2 text-sm text-gray-900 ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-indigo-600" />
              </div>

              <div class="col-span-full">
                <div class="flex gap-3">
                  <div class="flex h-6 shrink-0 items-center">
                    <div class="group grid size-4 grid-cols-1">
                      <input id="is_active" v-model="form.is_active" type="checkbox" class="col-start-1 row-start-1 appearance-none rounded-sm border border-gray-300 bg-white checked:border-indigo-600 checked:bg-indigo-600 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-indigo-600" />
                      <svg viewBox="0 0 14 14" fill="none" class="pointer-events-none col-start-1 row-start-1 size-3.5 self-center justify-self-center stroke-white group-has-disabled:stroke-gray-950/25"><path d="M3 8L6 11L11 3.5" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="opacity-0 group-has-checked:opacity-100" /></svg>
                    </div>
                  </div>
                  <div class="text-sm">
                    <label for="is_active" class="font-medium text-gray-900">Active</label>
                    <p class="text-xs text-gray-500">Make this product visible and available for purchase.</p>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- Actions -->
        <div class="flex items-center justify-end gap-x-3">
          <NuxtLink :to="`/products/${product.id}`" class="rounded-lg px-3.5 py-2 text-sm font-semibold text-gray-700 hover:text-gray-900 transition-colors">Cancel</NuxtLink>
          <button type="submit" :disabled="submitting" class="rounded-lg bg-indigo-600 px-3.5 py-2 text-sm font-semibold text-white shadow-sm hover:bg-indigo-500 transition-colors disabled:opacity-50">
            {{ submitting ? 'Saving...' : 'Save Changes' }}
          </button>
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
