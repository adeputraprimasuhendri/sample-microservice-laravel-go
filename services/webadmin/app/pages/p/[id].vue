<template>
  <div class="bg-white">
    <!-- Loading -->
    <div v-if="status === 'pending'" class="mx-auto max-w-2xl px-4 py-16 sm:px-6 lg:max-w-7xl lg:px-8">
      <p class="text-sm text-gray-500">Loading product...</p>
    </div>

    <!-- Error -->
    <div v-else-if="error" class="mx-auto max-w-2xl px-4 py-16 sm:px-6 lg:max-w-7xl lg:px-8">
      <p class="text-sm text-red-600">Product not found.</p>
      <NuxtLink to="/" class="mt-4 inline-block text-sm font-medium text-indigo-600 hover:text-indigo-500">&larr; Back to products</NuxtLink>
    </div>

    <main v-else-if="product" class="mx-auto max-w-2xl px-4 py-16 sm:px-6 sm:py-24 lg:max-w-7xl lg:px-8">
      <div class="lg:grid lg:grid-cols-2 lg:items-start lg:gap-x-8">

        <!-- Image gallery -->
        <div>
          <div class="aspect-square w-full overflow-hidden rounded-lg bg-gray-50">
            <img v-if="mainImageUrl" :src="mainImageUrl" :alt="product.name" class="size-full object-cover" />
            <div v-else class="flex size-full items-center justify-center">
              <span class="text-9xl font-bold text-gray-300 uppercase">{{ product.name.charAt(0) }}</span>
            </div>
          </div>
          <!-- Thumbnails -->
          <div v-if="images.length > 1" class="mt-4 grid grid-cols-4 gap-2">
            <button v-for="img in images" :key="img.id" type="button" class="aspect-square overflow-hidden rounded-md bg-gray-100 ring-2 transition-all" :class="selectedImageId === img.id ? 'ring-indigo-500' : 'ring-transparent hover:ring-gray-300'" @click="selectedImageId = img.id">
              <img :src="getPublicContentUrl(img.id)" :alt="img.original_name" class="size-full object-cover" />
            </button>
          </div>
        </div>

        <!-- Product info -->
        <div class="mt-10 sm:mt-16 lg:mt-0">
          <h1 class="text-3xl font-bold tracking-tight text-gray-900">{{ product.name }}</h1>

          <h2 class="sr-only">Product information</h2>

          <!-- Price -->
          <p v-if="product.prices && product.prices.length" class="mt-3 text-3xl tracking-tight text-gray-900">
            {{ formatPrice(product.prices[0].amount, product.prices[0].currency) }}
          </p>
          <p v-else class="mt-3 text-3xl tracking-tight text-gray-400">--</p>

          <!-- Additional prices -->
          <div v-if="product.prices && product.prices.length > 1" class="mt-3 flex flex-wrap items-center gap-x-4 gap-y-1">
            <span v-for="price in product.prices.slice(1)" :key="price.id" class="text-sm text-gray-500">
              <span class="capitalize">{{ price.price_type }}</span>: <span class="font-medium text-gray-900">{{ formatPrice(price.amount, price.currency) }}</span>
            </span>
          </div>

          <!-- Category badge -->
          <div v-if="product.category" class="mt-4">
            <span class="inline-flex items-center rounded-md bg-indigo-50 px-2.5 py-1 text-sm font-medium text-indigo-700 ring-1 ring-inset ring-indigo-700/10">
              {{ product.category.name }}
            </span>
          </div>

          <!-- Description -->
          <div class="mt-6">
            <h3 class="sr-only">Description</h3>
            <p v-if="product.description" class="text-base text-gray-700 whitespace-pre-wrap">{{ product.description }}</p>
            <p v-else class="text-sm text-gray-400 italic">No description provided.</p>
          </div>

          <!-- Additional details -->
          <section aria-labelledby="details-heading" class="mt-12">
            <h2 id="details-heading" class="sr-only">Additional details</h2>

            <div class="divide-y divide-gray-200 border-t border-gray-200">
              <!-- Specifications -->
              <details v-if="product.specs && product.specs.length" class="group" open>
                <summary class="flex cursor-pointer list-none items-center justify-between py-6 text-sm font-medium text-gray-900 group-open:text-indigo-600 [&::-webkit-details-marker]:hidden">
                  Specifications
                  <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" aria-hidden="true" class="ml-6 size-6 shrink-0 text-gray-400 group-open:text-indigo-400">
                    <path d="M12 4.5v15" stroke-linecap="round" class="group-open:hidden" />
                    <path d="M4.5 12h15" stroke-linecap="round" />
                  </svg>
                </summary>
                <ul role="list" class="list-disc space-y-1 pb-6 pl-5 text-sm/6 text-gray-700 marker:text-gray-300">
                  <li v-for="spec in product.specs" :key="spec.id" class="pl-2">
                    {{ spec.spec_type?.name || 'Spec' }}: <span class="font-medium">{{ spec.value }}</span>
                    <span v-if="spec.spec_type?.unit" class="text-gray-500">{{ spec.spec_type.unit }}</span>
                  </li>
                </ul>
              </details>

              <!-- Pricing tiers -->
              <details v-if="product.prices && product.prices.length" class="group">
                <summary class="flex cursor-pointer list-none items-center justify-between py-6 text-sm font-medium text-gray-900 group-open:text-indigo-600 [&::-webkit-details-marker]:hidden">
                  Pricing
                  <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" aria-hidden="true" class="ml-6 size-6 shrink-0 text-gray-400 group-open:text-indigo-400">
                    <path d="M12 4.5v15" stroke-linecap="round" class="group-open:hidden" />
                    <path d="M4.5 12h15" stroke-linecap="round" />
                  </svg>
                </summary>
                <ul role="list" class="list-disc space-y-1 pb-6 pl-5 text-sm/6 text-gray-700 marker:text-gray-300">
                  <li v-for="price in product.prices" :key="price.id" class="pl-2">
                    <span class="capitalize">{{ price.price_type }}</span>: <span class="font-medium">{{ formatPrice(price.amount, price.currency) }}</span>
                  </li>
                </ul>
              </details>

              <!-- Details -->
              <details class="group">
                <summary class="flex cursor-pointer list-none items-center justify-between py-6 text-sm font-medium text-gray-900 group-open:text-indigo-600 [&::-webkit-details-marker]:hidden">
                  Details
                  <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" aria-hidden="true" class="ml-6 size-6 shrink-0 text-gray-400 group-open:text-indigo-400">
                    <path d="M12 4.5v15" stroke-linecap="round" class="group-open:hidden" />
                    <path d="M4.5 12h15" stroke-linecap="round" />
                  </svg>
                </summary>
                <ul role="list" class="list-disc space-y-1 pb-6 pl-5 text-sm/6 text-gray-700 marker:text-gray-300">
                  <li class="pl-2">SKU: <span class="font-mono font-medium">{{ product.sku }}</span></li>
                  <li class="pl-2">Stock: <span class="font-medium">{{ product.stock_quantity }}</span> available</li>
                  <li v-if="product.slug" class="pl-2">Slug: <span class="font-mono font-medium">{{ product.slug }}</span></li>
                </ul>
              </details>
            </div>
          </section>
        </div>
      </div>
    </main>
  </div>
</template>

<script setup lang="ts">
import type { MediaFile } from '~/composables/useMedia'

const route = useRoute()
const { getProduct } = usePublicCatalog()
const { getPublicFiles, getPublicContentUrl } = useMedia()

const id = Number(route.params.id)
const { data: product, error, status } = await getProduct(id)

const imageParams = reactive({ entity_type: 'product', entity_id: id, sort: 'sort_order' as const })
const { data: imageResult } = await getPublicFiles(imageParams)
const images = computed<MediaFile[]>(() => imageResult.value?.data ?? [])
const selectedImageId = ref<number | null>(null)

watch(images, (imgs) => {
  if (imgs.length && !selectedImageId.value) {
    selectedImageId.value = imgs[0].id
  }
}, { immediate: true })

const mainImageUrl = computed(() => {
  if (selectedImageId.value) return getPublicContentUrl(selectedImageId.value)
  if (images.value.length) return getPublicContentUrl(images.value[0].id)
  return null
})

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
</script>
