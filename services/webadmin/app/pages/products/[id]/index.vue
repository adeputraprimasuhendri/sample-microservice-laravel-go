<template>
  <div class="px-4 sm:px-6 lg:px-8 py-8">
    <p v-if="status === 'pending'" class="text-sm text-gray-500">Loading...</p>
    <p v-else-if="error" class="text-sm text-red-600">Failed to load product: {{ error.message }}</p>

    <template v-else-if="product">
      <!-- Breadcrumb -->
      <nav class="mb-6">
        <ol class="flex items-center gap-x-2 text-sm text-gray-500">
          <li><NuxtLink to="/products" class="hover:text-gray-700">Products</NuxtLink></li>
          <li><svg class="size-4 shrink-0 text-gray-400" viewBox="0 0 20 20" fill="currentColor"><path fill-rule="evenodd" d="M8.22 5.22a.75.75 0 0 1 1.06 0l4.25 4.25a.75.75 0 0 1 0 1.06l-4.25 4.25a.75.75 0 0 1-1.06-1.06L11.94 10 8.22 6.28a.75.75 0 0 1 0-1.06Z" clip-rule="evenodd" /></svg></li>
          <li class="text-gray-900 font-medium">{{ product.name }}</li>
        </ol>
      </nav>

      <!-- Header Card -->
      <div class="rounded-xl bg-white shadow-sm ring-1 ring-gray-900/5 p-6 mb-8">
        <div class="sm:flex sm:items-start sm:justify-between">
          <div class="flex items-start gap-x-5">
            <div class="size-16 flex-none rounded-xl overflow-hidden shadow-lg" :class="firstImageUrl ? '' : 'bg-gradient-to-br from-indigo-500 to-purple-600 shadow-indigo-500/25'">
              <img v-if="firstImageUrl" :src="firstImageUrl" :alt="product.name" class="size-full object-cover" />
              <div v-else class="flex size-full items-center justify-center text-xl font-bold text-white uppercase">
                {{ product.name?.charAt(0) }}
              </div>
            </div>
            <div>
              <h1 class="text-xl font-semibold text-gray-900">{{ product.name }}</h1>
              <div class="mt-1.5 flex flex-wrap items-center gap-x-3 gap-y-1">
                <span class="inline-flex items-center gap-x-1.5 rounded-full px-2.5 py-0.5 text-xs font-medium" :class="product.is_active ? 'bg-emerald-50 text-emerald-700 ring-1 ring-emerald-600/20' : 'bg-red-50 text-red-700 ring-1 ring-red-600/20'">
                  <svg class="size-1.5 fill-current" :class="product.is_active ? 'text-emerald-500' : 'text-red-500'" viewBox="0 0 6 6" aria-hidden="true"><circle cx="3" cy="3" r="3" /></svg>
                  {{ product.is_active ? 'Active' : 'Inactive' }}
                </span>
                <span class="inline-flex items-center rounded-md bg-gray-50 px-2 py-0.5 text-xs font-medium text-gray-600 ring-1 ring-inset ring-gray-500/10">SKU: {{ product.sku }}</span>
                <span class="inline-flex items-center rounded-md bg-indigo-50 px-2 py-0.5 text-xs font-medium text-indigo-700 ring-1 ring-inset ring-indigo-700/10">{{ product.slug }}</span>
              </div>
            </div>
          </div>
          <div class="mt-4 sm:mt-0 flex items-center gap-x-3">
            <NuxtLink :to="`/products/${product.id}/edit`" class="inline-flex items-center gap-x-1.5 rounded-lg bg-white px-3.5 py-2 text-sm font-semibold text-gray-700 shadow-sm ring-1 ring-inset ring-gray-300 hover:bg-gray-50 transition-colors">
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
      <div class="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4 mb-8">
        <div class="rounded-xl bg-white shadow-sm ring-1 ring-gray-900/5 p-5">
          <div class="flex items-center gap-x-3">
            <div class="rounded-lg bg-blue-50 p-2.5">
              <svg class="size-5 text-blue-600" viewBox="0 0 20 20" fill="currentColor"><path d="M10.75 10.818v2.614A3.13 3.13 0 0 0 11.888 13c.482-.315.612-.648.612-.875 0-.227-.13-.56-.612-.875a3.13 3.13 0 0 0-1.138-.432ZM8.33 8.62c.053.055.115.11.184.164.208.16.46.284.736.363V6.603a2.45 2.45 0 0 0-.35.13c-.14.065-.27.143-.386.233-.377.292-.514.627-.514.909 0 .184.058.39.202.592.037.051.08.102.128.152Z" /><path fill-rule="evenodd" d="M18 10a8 8 0 1 1-16 0 8 8 0 0 1 16 0Zm-8-6a.75.75 0 0 1 .75.75v.316a3.78 3.78 0 0 1 1.653.713c.426.33.744.74.925 1.2a.75.75 0 0 1-1.395.55 1.35 1.35 0 0 0-.447-.563 2.187 2.187 0 0 0-.736-.363V9.3c.698.093 1.383.32 1.959.696.787.514 1.29 1.27 1.29 2.13 0 .86-.504 1.616-1.29 2.13-.576.377-1.261.603-1.96.696v.299a.75.75 0 1 1-1.5 0v-.3c-.697-.092-1.382-.318-1.958-.695-.482-.315-.857-.717-1.078-1.188a.75.75 0 1 1 1.359-.636c.08.173.245.376.54.569.225.147.49.263.786.353v-2.998a5.56 5.56 0 0 1-1.959-.696C4.291 9.645 3.787 8.89 3.787 8.029c0-.86.504-1.616 1.29-2.13.577-.377 1.262-.603 1.96-.696V4.75A.75.75 0 0 1 10 4Z" clip-rule="evenodd" /></svg>
            </div>
            <div>
              <p class="text-xs font-medium text-gray-500">Price</p>
              <p class="text-lg font-semibold text-gray-900">
                <template v-if="prices && prices.length">{{ prices[0].amount }} {{ prices[0].currency }}</template>
                <template v-else>--</template>
              </p>
            </div>
          </div>
        </div>
        <div class="rounded-xl bg-white shadow-sm ring-1 ring-gray-900/5 p-5">
          <div class="flex items-center gap-x-3">
            <div class="rounded-lg bg-amber-50 p-2.5">
              <svg class="size-5 text-amber-600" viewBox="0 0 20 20" fill="currentColor"><path d="M1 4.75C1 3.784 1.784 3 2.75 3h14.5c.966 0 1.75.784 1.75 1.75v10.515a1.75 1.75 0 0 1-1.75 1.75h-1.5c-.078 0-.155-.005-.23-.015H4.48c-.075.01-.152.015-.23.015h-1.5A1.75 1.75 0 0 1 1 15.265V4.75Zm2.5 7.5v2.515c0 .138.112.25.25.25h1a.25.25 0 0 0 .25-.25V12.25H3.5Zm12 2.765V12.25H15v2.765a.25.25 0 0 0 .25.25h1a.25.25 0 0 0 .25-.25ZM15 10.75h1.5V8H15v2.75Zm0-4.25h1.5V4.75a.25.25 0 0 0-.25-.25h-1a.25.25 0 0 0-.25.25V6.5ZM3.5 6.5V4.75a.25.25 0 0 1 .25-.25h1a.25.25 0 0 1 .25.25V6.5H3.5ZM3.5 8v2.75H5V8H3.5Zm3-3.5v11h8.5v-11h-8.5Z" /></svg>
            </div>
            <div>
              <p class="text-xs font-medium text-gray-500">Stock</p>
              <p class="text-lg font-semibold text-gray-900">{{ product.stock_quantity }}</p>
            </div>
          </div>
        </div>
        <div class="rounded-xl bg-white shadow-sm ring-1 ring-gray-900/5 p-5">
          <div class="flex items-center gap-x-3">
            <div class="rounded-lg bg-purple-50 p-2.5">
              <svg class="size-5 text-purple-600" viewBox="0 0 20 20" fill="currentColor"><path fill-rule="evenodd" d="M6 3.75A2.75 2.75 0 0 1 8.75 1h2.5A2.75 2.75 0 0 1 14 3.75v.443c.572.055 1.14.122 1.706.2C17.053 4.582 18 5.75 18 7.07v3.469c0 1.126-.694 2.191-1.83 2.54-1.952.599-4.024.921-6.17.921s-4.219-.322-6.17-.921C2.694 12.73 2 11.665 2 10.539V7.07c0-1.321.947-2.489 2.294-2.676A41.047 41.047 0 0 1 6 4.193V3.75Zm6.5 0v.325a41.622 41.622 0 0 0-5 0V3.75c0-.69.56-1.25 1.25-1.25h2.5c.69 0 1.25.56 1.25 1.25ZM10 10a1 1 0 0 0-1 1v.01a1 1 0 0 0 1 1h.01a1 1 0 0 0 1-1V11a1 1 0 0 0-1-1H10Z" clip-rule="evenodd" /><path d="M3 15.055v-.684c.126.053.255.1.39.142 2.092.642 4.313.987 6.61.987 2.297 0 4.518-.345 6.61-.987.135-.041.264-.089.39-.142v.684c0 1.347-.985 2.53-2.363 2.686a41.454 41.454 0 0 1-9.274 0C3.985 17.585 3 16.402 3 15.055Z" /></svg>
            </div>
            <div>
              <p class="text-xs font-medium text-gray-500">Merchant</p>
              <p class="text-sm font-semibold text-gray-900">
                <NuxtLink :to="`/merchant-profiles/${product.merchant_id}`" class="text-indigo-600 hover:text-indigo-500">
                  {{ merchantProfile?.store_name || product.merchant_id }}
                </NuxtLink>
              </p>
            </div>
          </div>
        </div>
        <div class="rounded-xl bg-white shadow-sm ring-1 ring-gray-900/5 p-5">
          <div class="flex items-center gap-x-3">
            <div class="rounded-lg bg-emerald-50 p-2.5">
              <svg class="size-5 text-emerald-600" viewBox="0 0 20 20" fill="currentColor"><path fill-rule="evenodd" d="M2 3.5A1.5 1.5 0 0 1 3.5 2h9A1.5 1.5 0 0 1 14 3.5v11.75A2.75 2.75 0 0 0 16.75 18h-12A2.75 2.75 0 0 1 2 15.25V3.5Zm3.75 7a.75.75 0 0 0 0 1.5h4.5a.75.75 0 0 0 0-1.5h-4.5Zm0 3a.75.75 0 0 0 0 1.5h4.5a.75.75 0 0 0 0-1.5h-4.5ZM5 5.75A.75.75 0 0 1 5.75 5h4.5a.75.75 0 0 1 .75.75v2.5a.75.75 0 0 1-.75.75h-4.5A.75.75 0 0 1 5 8.25v-2.5Z" clip-rule="evenodd" /><path d="M16.5 6.5h-1v8.25a1.25 1.25 0 1 0 2.5 0V8a1.5 1.5 0 0 0-1.5-1.5Z" /></svg>
            </div>
            <div>
              <p class="text-xs font-medium text-gray-500">Category</p>
              <p class="text-sm font-semibold text-gray-900">
                <NuxtLink v-if="product.category" :to="`/categories/${product.category.id}`" class="text-indigo-600 hover:text-indigo-500">
                  {{ product.category.name }}
                </NuxtLink>
                <span v-else class="text-gray-400">{{ product.category_id }}</span>
              </p>
            </div>
          </div>
        </div>
      </div>

      <!-- Details + Description Grid -->
      <div class="grid grid-cols-1 lg:grid-cols-3 gap-8 mb-8">
        <!-- Details Card -->
        <div class="lg:col-span-2 rounded-xl bg-white shadow-sm ring-1 ring-gray-900/5">
          <div class="border-b border-gray-100 px-6 py-4">
            <h2 class="text-sm font-semibold text-gray-900">Product Details</h2>
          </div>
          <dl class="divide-y divide-gray-100 px-6">
            <div class="py-3.5 sm:grid sm:grid-cols-3 sm:gap-4">
              <dt class="text-sm font-medium text-gray-500">Slug</dt>
              <dd class="mt-1 text-sm text-gray-900 sm:col-span-2 sm:mt-0 font-mono">{{ product.slug }}</dd>
            </div>
            <div class="py-3.5 sm:grid sm:grid-cols-3 sm:gap-4">
              <dt class="text-sm font-medium text-gray-500">SKU</dt>
              <dd class="mt-1 text-sm text-gray-900 sm:col-span-2 sm:mt-0 font-mono">{{ product.sku }}</dd>
            </div>
            <div class="py-3.5 sm:grid sm:grid-cols-3 sm:gap-4">
              <dt class="text-sm font-medium text-gray-500">Merchant</dt>
              <dd class="mt-1 text-sm sm:col-span-2 sm:mt-0">
                <NuxtLink :to="`/merchant-profiles/${product.merchant_id}`" class="text-indigo-600 hover:text-indigo-500 font-medium">
                  {{ merchantProfile?.store_name || product.merchant_id }}
                </NuxtLink>
              </dd>
            </div>
            <div class="py-3.5 sm:grid sm:grid-cols-3 sm:gap-4">
              <dt class="text-sm font-medium text-gray-500">Category</dt>
              <dd class="mt-1 text-sm sm:col-span-2 sm:mt-0">
                <NuxtLink v-if="product.category" :to="`/categories/${product.category.id}`" class="text-indigo-600 hover:text-indigo-500 font-medium">
                  {{ product.category.name }}
                </NuxtLink>
                <span v-else class="text-gray-400">{{ product.category_id }}</span>
              </dd>
            </div>
            <div class="py-3.5 sm:grid sm:grid-cols-3 sm:gap-4">
              <dt class="text-sm font-medium text-gray-500">Stock</dt>
              <dd class="mt-1 text-sm text-gray-900 sm:col-span-2 sm:mt-0 font-semibold">{{ product.stock_quantity }}</dd>
            </div>
            <div class="py-3.5 sm:grid sm:grid-cols-3 sm:gap-4">
              <dt class="text-sm font-medium text-gray-500">Created</dt>
              <dd class="mt-1 text-sm text-gray-900 sm:col-span-2 sm:mt-0">{{ new Date(product.created_at).toLocaleString() }}</dd>
            </div>
            <div class="py-3.5 sm:grid sm:grid-cols-3 sm:gap-4">
              <dt class="text-sm font-medium text-gray-500">Updated</dt>
              <dd class="mt-1 text-sm text-gray-900 sm:col-span-2 sm:mt-0">{{ new Date(product.updated_at).toLocaleString() }}</dd>
            </div>
          </dl>
        </div>

        <!-- Description Card -->
        <div class="rounded-xl bg-white shadow-sm ring-1 ring-gray-900/5">
          <div class="border-b border-gray-100 px-6 py-4">
            <h2 class="text-sm font-semibold text-gray-900">Description</h2>
          </div>
          <div class="px-6 py-4">
            <p v-if="product.description" class="text-sm text-gray-700 leading-relaxed whitespace-pre-wrap">{{ product.description }}</p>
            <p v-else class="text-sm text-gray-400 italic">No description provided.</p>
          </div>
        </div>
      </div>

      <!-- Images Card -->
      <div class="rounded-xl bg-white shadow-sm ring-1 ring-gray-900/5 mb-8">
        <div class="border-b border-gray-100 px-6 py-4 flex items-center justify-between">
          <div>
            <h2 class="text-sm font-semibold text-gray-900">Images</h2>
            <p class="mt-0.5 text-xs text-gray-500">{{ images.length }} {{ images.length === 1 ? 'image' : 'images' }} uploaded</p>
          </div>
          <label class="cursor-pointer text-xs font-semibold text-indigo-600 hover:text-indigo-500">
            <span>{{ uploading ? 'Uploading...' : '+ Upload image' }}</span>
            <input type="file" accept="image/*" multiple class="sr-only" :disabled="uploading" @change="onUploadImages" />
          </label>
        </div>

        <p v-if="imageError" class="px-6 pt-3 text-xs text-red-600">{{ imageError }}</p>

        <div v-if="images.length" class="p-6">
          <div class="grid grid-cols-2 gap-4 sm:grid-cols-3 lg:grid-cols-4">
            <div v-for="img in images" :key="img.id" class="group relative overflow-hidden rounded-lg bg-gray-100">
              <img v-if="imageUrls[img.id]" :src="imageUrls[img.id]" :alt="img.original_name" class="aspect-square size-full object-cover" />
              <div v-else class="flex aspect-square items-center justify-center">
                <svg class="size-8 animate-spin text-gray-300" viewBox="0 0 24 24" fill="none"><circle cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4" class="opacity-25" /><path d="M4 12a8 8 0 018-8" stroke="currentColor" stroke-width="4" stroke-linecap="round" class="opacity-75" /></svg>
              </div>
              <div class="absolute inset-0 flex items-end bg-gradient-to-t from-black/50 to-transparent opacity-0 transition-opacity group-hover:opacity-100">
                <div class="flex w-full items-center justify-between px-3 py-2">
                  <span class="truncate text-xs text-white">{{ img.original_name }}</span>
                  <button type="button" class="shrink-0 rounded-full bg-red-600 p-1 text-white hover:bg-red-500 cursor-pointer" @click="onDeleteImage(img.id)">
                    <svg class="size-3.5" viewBox="0 0 20 20" fill="currentColor"><path fill-rule="evenodd" d="M8.75 1A2.75 2.75 0 0 0 6 3.75v.443c-.795.077-1.584.176-2.365.298a.75.75 0 1 0 .23 1.482l.149-.022.841 10.518A2.75 2.75 0 0 0 7.596 19h4.807a2.75 2.75 0 0 0 2.742-2.53l.841-10.52.149.023a.75.75 0 0 0 .23-1.482A41.03 41.03 0 0 0 14 4.193V3.75A2.75 2.75 0 0 0 11.25 1h-2.5ZM10 4c.84 0 1.673.025 2.5.075V3.75c0-.69-.56-1.25-1.25-1.25h-2.5c-.69 0-1.25.56-1.25 1.25v.325C8.327 4.025 9.16 4 10 4ZM8.58 7.72a.75.75 0 0 0-1.5.06l.3 7.5a.75.75 0 1 0 1.5-.06l-.3-7.5Zm4.34.06a.75.75 0 1 0-1.5-.06l-.3 7.5a.75.75 0 1 0 1.5.06l.3-7.5Z" clip-rule="evenodd" /></svg>
                  </button>
                </div>
              </div>
            </div>
          </div>
        </div>
        <div v-else class="px-6 py-10 text-center">
          <svg class="mx-auto size-10 text-gray-300" viewBox="0 0 20 20" fill="currentColor"><path fill-rule="evenodd" d="M1 5.25A2.25 2.25 0 0 1 3.25 3h13.5A2.25 2.25 0 0 1 19 5.25v9.5A2.25 2.25 0 0 1 16.75 17H3.25A2.25 2.25 0 0 1 1 14.75v-9.5Zm1.5 5.81v3.69c0 .414.336.75.75.75h13.5a.75.75 0 0 0 .75-.75v-2.69l-2.22-2.219a.75.75 0 0 0-1.06 0l-1.91 1.909a.75.75 0 0 1-1.06 0L6.97 7.53a.75.75 0 0 0-1.06 0L2.5 10.94v.12ZM12.5 7a1 1 0 1 1 2 0 1 1 0 0 1-2 0Z" clip-rule="evenodd" /></svg>
          <p class="mt-2 text-sm text-gray-500">No images yet</p>
          <p class="text-xs text-gray-400">Click "+ Upload image" to add product photos.</p>
        </div>
      </div>

      <!-- Prices Card -->
      <div class="rounded-xl bg-white shadow-sm ring-1 ring-gray-900/5 mb-8">
        <div class="border-b border-gray-100 px-6 py-4 flex items-center justify-between">
          <div>
            <h2 class="text-sm font-semibold text-gray-900">Prices</h2>
            <p class="mt-0.5 text-xs text-gray-500">{{ prices?.length || 0 }} pricing {{ prices?.length === 1 ? 'tier' : 'tiers' }}</p>
          </div>
          <button type="button" class="text-xs font-semibold text-indigo-600 hover:text-indigo-500" @click="showAddPrice = !showAddPrice">
            {{ showAddPrice ? 'Cancel' : '+ Add price' }}
          </button>
        </div>

        <!-- Add Price Form (collapsible) -->
        <div v-if="showAddPrice" class="border-b border-gray-100 bg-gray-50/50 px-6 py-4">
          <div class="grid grid-cols-1 gap-x-4 gap-y-3 sm:grid-cols-7">
            <div class="sm:col-span-2">
              <label for="new_price_type" class="block text-xs font-medium text-gray-700 mb-1">Type</label>
              <input id="new_price_type" v-model="newPrice.price_type" type="text" placeholder="e.g. retail" class="block w-full rounded-lg bg-white px-3 py-2 text-sm text-gray-900 ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-indigo-600" />
            </div>
            <div class="sm:col-span-2">
              <label for="new_price_amount" class="block text-xs font-medium text-gray-700 mb-1">Amount</label>
              <input id="new_price_amount" v-model="newPrice.amount" type="text" placeholder="0.00" class="block w-full rounded-lg bg-white px-3 py-2 text-sm text-gray-900 ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-indigo-600" />
            </div>
            <div class="sm:col-span-2">
              <label for="new_price_currency" class="block text-xs font-medium text-gray-700 mb-1">Currency</label>
              <input id="new_price_currency" v-model="newPrice.currency" type="text" maxlength="3" placeholder="USD" class="block w-full rounded-lg bg-white px-3 py-2 text-sm text-gray-900 ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-indigo-600" />
            </div>
            <div class="sm:col-span-1 flex items-end">
              <button type="button" class="w-full rounded-lg bg-indigo-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-indigo-500 transition-colors" @click="onAddPrice">Add</button>
            </div>
          </div>
          <p v-if="priceError" class="mt-2 text-xs text-red-600">{{ priceError }}</p>
        </div>

        <!-- Prices Table -->
        <div v-if="prices && prices.length" class="overflow-x-auto">
          <table class="min-w-full divide-y divide-gray-200">
            <thead class="bg-gray-50/50">
              <tr>
                <th scope="col" class="py-3 pr-3 pl-6 text-left text-xs font-semibold uppercase tracking-wider text-gray-500">Type</th>
                <th scope="col" class="px-3 py-3 text-right text-xs font-semibold uppercase tracking-wider text-gray-500">Amount</th>
                <th scope="col" class="px-3 py-3 text-left text-xs font-semibold uppercase tracking-wider text-gray-500">Currency</th>
                <th scope="col" class="py-3 pr-6 pl-3">
                  <span class="sr-only">Actions</span>
                </th>
              </tr>
            </thead>
            <tbody class="divide-y divide-gray-100">
              <tr v-for="price in prices" :key="price.id" class="hover:bg-gray-50/50 transition-colors">
                <template v-if="editingPriceId === price.id">
                  <td class="py-3 pr-3 pl-6 whitespace-nowrap">
                    <input v-model="editForm.price_type" type="text" class="block w-full rounded-lg bg-white px-3 py-1.5 text-sm text-gray-900 ring-1 ring-inset ring-gray-300 focus:ring-2 focus:ring-inset focus:ring-indigo-600">
                  </td>
                  <td class="px-3 py-3 whitespace-nowrap">
                    <input v-model="editForm.amount" type="text" class="block w-full rounded-lg bg-white px-3 py-1.5 text-sm text-gray-900 text-right ring-1 ring-inset ring-gray-300 focus:ring-2 focus:ring-inset focus:ring-indigo-600">
                  </td>
                  <td class="px-3 py-3 whitespace-nowrap">
                    <input v-model="editForm.currency" type="text" maxlength="3" class="block w-20 rounded-lg bg-white px-3 py-1.5 text-sm text-gray-900 ring-1 ring-inset ring-gray-300 focus:ring-2 focus:ring-inset focus:ring-indigo-600">
                  </td>
                  <td class="py-3 pr-6 pl-3 text-right whitespace-nowrap">
                    <button type="button" class="text-xs font-semibold text-indigo-600 hover:text-indigo-500 cursor-pointer" @click="onSavePrice(price.id)">Save</button>
                    <span class="mx-2 text-gray-200">|</span>
                    <button type="button" class="text-xs font-semibold text-gray-500 hover:text-gray-700 cursor-pointer" @click="editingPriceId = null">Cancel</button>
                  </td>
                </template>
                <template v-else>
                  <td class="py-3 pr-3 pl-6 text-sm font-medium whitespace-nowrap text-gray-900">
                    <span class="inline-flex items-center rounded-md bg-blue-50 px-2 py-0.5 text-xs font-medium text-blue-700 ring-1 ring-inset ring-blue-700/10">{{ price.price_type }}</span>
                  </td>
                  <td class="px-3 py-3 text-sm whitespace-nowrap text-gray-900 text-right font-semibold tabular-nums">{{ price.amount }}</td>
                  <td class="px-3 py-3 text-sm whitespace-nowrap text-gray-500 font-mono">{{ price.currency }}</td>
                  <td class="py-3 pr-6 pl-3 text-right text-sm whitespace-nowrap">
                    <button type="button" class="text-xs font-semibold text-indigo-600 hover:text-indigo-500 cursor-pointer" @click="onEditPrice(price)">Edit</button>
                    <span class="mx-2 text-gray-200">|</span>
                    <button type="button" class="text-xs font-semibold text-red-600 hover:text-red-500 cursor-pointer" @click="onDeletePrice(price.id)">Delete</button>
                  </td>
                </template>
              </tr>
            </tbody>
          </table>
        </div>
        <div v-else class="px-6 py-10 text-center">
          <svg class="mx-auto size-10 text-gray-300" viewBox="0 0 20 20" fill="currentColor"><path d="M10.75 10.818v2.614A3.13 3.13 0 0 0 11.888 13c.482-.315.612-.648.612-.875 0-.227-.13-.56-.612-.875a3.13 3.13 0 0 0-1.138-.432ZM8.33 8.62c.053.055.115.11.184.164.208.16.46.284.736.363V6.603a2.45 2.45 0 0 0-.35.13c-.14.065-.27.143-.386.233-.377.292-.514.627-.514.909 0 .184.058.39.202.592.037.051.08.102.128.152Z" /><path fill-rule="evenodd" d="M18 10a8 8 0 1 1-16 0 8 8 0 0 1 16 0Zm-8-6a.75.75 0 0 1 .75.75v.316a3.78 3.78 0 0 1 1.653.713c.426.33.744.74.925 1.2a.75.75 0 0 1-1.395.55 1.35 1.35 0 0 0-.447-.563 2.187 2.187 0 0 0-.736-.363V9.3c.698.093 1.383.32 1.959.696.787.514 1.29 1.27 1.29 2.13 0 .86-.504 1.616-1.29 2.13-.576.377-1.261.603-1.96.696v.299a.75.75 0 1 1-1.5 0v-.3c-.697-.092-1.382-.318-1.958-.695-.482-.315-.857-.717-1.078-1.188a.75.75 0 1 1 1.359-.636c.08.173.245.376.54.569.225.147.49.263.786.353v-2.998a5.56 5.56 0 0 1-1.959-.696C4.291 9.645 3.787 8.89 3.787 8.029c0-.86.504-1.616 1.29-2.13.577-.377 1.262-.603 1.96-.696V4.75A.75.75 0 0 1 10 4Z" clip-rule="evenodd" /></svg>
          <p class="mt-2 text-sm text-gray-500">No prices yet</p>
          <p class="text-xs text-gray-400">Click "+ Add price" to create a pricing tier.</p>
        </div>
      </div>

      <!-- Specs Card -->
      <div class="rounded-xl bg-white shadow-sm ring-1 ring-gray-900/5 mb-8">
        <div class="border-b border-gray-100 px-6 py-4 flex items-center justify-between">
          <div>
            <h2 class="text-sm font-semibold text-gray-900">Specifications</h2>
            <p class="mt-0.5 text-xs text-gray-500">{{ specs?.length || 0 }} {{ specs?.length === 1 ? 'spec' : 'specs' }} defined</p>
          </div>
          <button type="button" class="text-xs font-semibold text-indigo-600 hover:text-indigo-500" @click="showAddSpec = !showAddSpec">
            {{ showAddSpec ? 'Cancel' : '+ Add spec' }}
          </button>
        </div>

        <!-- Add Spec Form (collapsible) -->
        <div v-if="showAddSpec" class="border-b border-gray-100 bg-gray-50/50 px-6 py-4">
          <div class="grid grid-cols-1 gap-x-4 gap-y-3 sm:grid-cols-7">
            <div class="sm:col-span-3">
              <label for="new_spec_type" class="block text-xs font-medium text-gray-700 mb-1">Spec Type</label>
              <div class="grid grid-cols-1">
                <select id="new_spec_type" v-model="newSpec.spec_type_id" class="col-start-1 row-start-1 w-full appearance-none rounded-lg bg-white py-2 pr-8 pl-3 text-sm text-gray-900 ring-1 ring-inset ring-gray-300 focus:ring-2 focus:ring-inset focus:ring-indigo-600">
                  <option :value="null" disabled>-- Select --</option>
                  <option v-for="st in specTypes" :key="st.id" :value="st.id">
                    {{ st.name }} ({{ st.data_type }})
                  </option>
                </select>
                <svg viewBox="0 0 16 16" fill="currentColor" aria-hidden="true" class="pointer-events-none col-start-1 row-start-1 mr-2 size-5 self-center justify-self-end text-gray-500 sm:size-4">
                  <path d="M4.22 6.22a.75.75 0 0 1 1.06 0L8 8.94l2.72-2.72a.75.75 0 1 1 1.06 1.06l-3.25 3.25a.75.75 0 0 1-1.06 0L4.22 7.28a.75.75 0 0 1 0-1.06Z" clip-rule="evenodd" fill-rule="evenodd" />
                </svg>
              </div>
            </div>
            <div class="sm:col-span-3">
              <label for="new_spec_value" class="block text-xs font-medium text-gray-700 mb-1">Value</label>
              <input id="new_spec_value" v-model="newSpec.value" type="text" placeholder="Value" class="block w-full rounded-lg bg-white px-3 py-2 text-sm text-gray-900 ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-indigo-600" />
            </div>
            <div class="sm:col-span-1 flex items-end">
              <button type="button" class="w-full rounded-lg bg-indigo-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-indigo-500 transition-colors" @click="onAddSpec">Add</button>
            </div>
          </div>
          <p v-if="specError" class="mt-2 text-xs text-red-600">{{ specError }}</p>
        </div>

        <!-- Specs Table -->
        <div v-if="specs && specs.length" class="overflow-x-auto">
          <table class="min-w-full divide-y divide-gray-200">
            <thead class="bg-gray-50/50">
              <tr>
                <th scope="col" class="py-3 pr-3 pl-6 text-left text-xs font-semibold uppercase tracking-wider text-gray-500">Spec Type</th>
                <th scope="col" class="px-3 py-3 text-left text-xs font-semibold uppercase tracking-wider text-gray-500">Value</th>
                <th scope="col" class="px-3 py-3 text-left text-xs font-semibold uppercase tracking-wider text-gray-500">Unit</th>
                <th scope="col" class="py-3 pr-6 pl-3">
                  <span class="sr-only">Actions</span>
                </th>
              </tr>
            </thead>
            <tbody class="divide-y divide-gray-100">
              <tr v-for="spec in specs" :key="spec.id" class="hover:bg-gray-50/50 transition-colors">
                <template v-if="editingSpecId === spec.id">
                  <td class="py-3 pr-3 pl-6 whitespace-nowrap">
                    <select v-model="editSpecForm.spec_type_id" class="block w-full rounded-lg bg-white py-1.5 pr-8 pl-3 text-sm text-gray-900 ring-1 ring-inset ring-gray-300 focus:ring-2 focus:ring-inset focus:ring-indigo-600">
                      <option v-for="st in specTypes" :key="st.id" :value="st.id">
                        {{ st.name }} ({{ st.data_type }})
                      </option>
                    </select>
                  </td>
                  <td class="px-3 py-3 whitespace-nowrap">
                    <input v-model="editSpecForm.value" type="text" class="block w-full rounded-lg bg-white px-3 py-1.5 text-sm text-gray-900 ring-1 ring-inset ring-gray-300 focus:ring-2 focus:ring-inset focus:ring-indigo-600">
                  </td>
                  <td class="px-3 py-3 text-sm whitespace-nowrap text-gray-500">
                    {{ specTypes?.find((st) => st.id === editSpecForm.spec_type_id)?.unit || '-' }}
                  </td>
                  <td class="py-3 pr-6 pl-3 text-right whitespace-nowrap">
                    <button type="button" class="text-xs font-semibold text-indigo-600 hover:text-indigo-500 cursor-pointer" @click="onSaveSpec(spec.id)">Save</button>
                    <span class="mx-2 text-gray-200">|</span>
                    <button type="button" class="text-xs font-semibold text-gray-500 hover:text-gray-700 cursor-pointer" @click="editingSpecId = null">Cancel</button>
                  </td>
                </template>
                <template v-else>
                  <td class="py-3 pr-3 pl-6 text-sm font-medium whitespace-nowrap text-gray-900">
                    <span class="inline-flex items-center rounded-md bg-purple-50 px-2 py-0.5 text-xs font-medium text-purple-700 ring-1 ring-inset ring-purple-700/10">{{ spec.spec_type?.name || spec.spec_type_id }}</span>
                  </td>
                  <td class="px-3 py-3 text-sm whitespace-nowrap text-gray-900 font-semibold">{{ spec.value }}</td>
                  <td class="px-3 py-3 text-sm whitespace-nowrap text-gray-500">{{ spec.spec_type?.unit || '-' }}</td>
                  <td class="py-3 pr-6 pl-3 text-right text-sm whitespace-nowrap">
                    <button type="button" class="text-xs font-semibold text-indigo-600 hover:text-indigo-500 cursor-pointer" @click="onEditSpec(spec)">Edit</button>
                    <span class="mx-2 text-gray-200">|</span>
                    <button type="button" class="text-xs font-semibold text-red-600 hover:text-red-500 cursor-pointer" @click="onDeleteSpec(spec.id)">Delete</button>
                  </td>
                </template>
              </tr>
            </tbody>
          </table>
        </div>
        <div v-else class="px-6 py-10 text-center">
          <svg class="mx-auto size-10 text-gray-300" viewBox="0 0 20 20" fill="currentColor"><path fill-rule="evenodd" d="M6 3.75A2.75 2.75 0 0 1 8.75 1h2.5A2.75 2.75 0 0 1 14 3.75v.443c.572.055 1.14.122 1.706.2C17.053 4.582 18 5.75 18 7.07v3.469c0 1.126-.694 2.191-1.83 2.54-1.952.599-4.024.921-6.17.921s-4.219-.322-6.17-.921C2.694 12.73 2 11.665 2 10.539V7.07c0-1.321.947-2.489 2.294-2.676A41.047 41.047 0 0 1 6 4.193V3.75Zm6.5 0v.325a41.622 41.622 0 0 0-5 0V3.75c0-.69.56-1.25 1.25-1.25h2.5c.69 0 1.25.56 1.25 1.25ZM10 10a1 1 0 0 0-1 1v.01a1 1 0 0 0 1 1h.01a1 1 0 0 0 1-1V11a1 1 0 0 0-1-1H10Z" clip-rule="evenodd" /><path d="M3 15.055v-.684c.126.053.255.1.39.142 2.092.642 4.313.987 6.61.987 2.297 0 4.518-.345 6.61-.987.135-.041.264-.089.39-.142v.684c0 1.347-.985 2.53-2.363 2.686a41.454 41.454 0 0 1-9.274 0C3.985 17.585 3 16.402 3 15.055Z" /></svg>
          <p class="mt-2 text-sm text-gray-500">No specifications yet</p>
          <p class="text-xs text-gray-400">Click "+ Add spec" to define product specifications.</p>
        </div>
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
import type { ProductPrice, ProductSpec } from '~/composables/useProducts'
import type { MediaFile } from '~/composables/useMedia'

const route = useRoute()
const router = useRouter()
const { getProduct, deleteProduct } = useProducts()
const { getPrices, createPrice, updatePrice, deletePrice } = useProductPrices()
const { getSpecs, createSpec, updateSpec, deleteSpec } = useProductSpecs()
const { getSpecTypes } = useSpecTypes()
const { getMerchantProfile } = useMerchantProfiles()
const { getFiles, getFileUrl, uploadFile, deleteFile } = useMedia()

const id = Number(route.params.id)
const { data: product, error, status } = await getProduct(id)
const { data: prices, refresh: refreshPrices } = await getPrices(id)
const { data: specs, refresh: refreshSpecs } = await getSpecs(id)
const { data: specTypes } = await getSpecTypes()
const { data: merchantProfile } = product.value?.merchant_id
  ? await getMerchantProfile(product.value.merchant_id)
  : { data: ref(null) }

const priceError = ref('')
const showAddPrice = ref(false)
const showAddSpec = ref(false)

// --- Images ---
const imageParams = reactive({ entity_type: 'product', entity_id: id, sort: 'sort_order' as const })
const { data: imageResult, refresh: refreshImages } = await getFiles(imageParams)
const images = computed<MediaFile[]>(() => imageResult.value?.data ?? [])
const imageUrls = ref<Record<number, string>>({})
const imageError = ref('')
const uploading = ref(false)

const firstImageUrl = computed(() => {
  const first = images.value[0]
  return first ? imageUrls.value[first.id] : null
})

function loadImageUrls() {
  for (const img of images.value) {
    if (!imageUrls.value[img.id]) {
      const result = getFileUrl(img.id)
      imageUrls.value[img.id] = result.url
    }
  }
}

watch(images, () => loadImageUrls(), { immediate: true })

async function onUploadImages(event: Event) {
  const input = event.target as HTMLInputElement
  const files = input.files
  if (!files?.length) return

  uploading.value = true
  imageError.value = ''
  try {
    for (let i = 0; i < files.length; i++) {
      await uploadFile(files[i], { entity_type: 'product', entity_id: id, sort_order: images.value.length + i })
    }
    await refreshImages()
  } catch (e: any) {
    imageError.value = e.data?.message || e.message || 'Failed to upload image'
  } finally {
    uploading.value = false
    input.value = ''
  }
}

async function onDeleteImage(imageId: number) {
  if (!confirm('Delete this image?')) return
  try {
    await deleteFile(imageId)
    delete imageUrls.value[imageId]
    await refreshImages()
  } catch (e: any) {
    alert(e.data?.message || e.message || 'Failed to delete image')
  }
}

// Add price
const newPrice = reactive({ price_type: '', amount: '', currency: '' })

async function onAddPrice() {
  priceError.value = ''
  if (!newPrice.price_type || !newPrice.amount) {
    priceError.value = 'Type and amount are required.'
    return
  }
  try {
    const payload: any = { price_type: newPrice.price_type, amount: newPrice.amount }
    if (newPrice.currency) payload.currency = newPrice.currency
    await createPrice(id, payload)
    newPrice.price_type = ''
    newPrice.amount = ''
    newPrice.currency = ''
    await refreshPrices()
  } catch (e: any) {
    priceError.value = e.data?.message || e.data?.errors?.price_type || e.message || 'Failed to add price'
  }
}

// Edit price
const editingPriceId = ref<number | null>(null)
const editForm = reactive({ price_type: '', amount: '', currency: '' })

function onEditPrice(price: ProductPrice) {
  editingPriceId.value = price.id
  editForm.price_type = price.price_type
  editForm.amount = price.amount
  editForm.currency = price.currency
}

async function onSavePrice(priceId: number) {
  priceError.value = ''
  try {
    const original = prices.value?.find((p) => p.id === priceId)
    const payload: Record<string, any> = {}
    if (editForm.price_type !== original?.price_type) payload.price_type = editForm.price_type
    if (editForm.amount !== original?.amount) payload.amount = editForm.amount
    if (editForm.currency !== original?.currency) payload.currency = editForm.currency

    if (Object.keys(payload).length) {
      await updatePrice(id, priceId, payload)
    }
    editingPriceId.value = null
    await refreshPrices()
  } catch (e: any) {
    priceError.value = e.data?.message || e.message || 'Failed to update price'
  }
}

// Delete price
async function onDeletePrice(priceId: number) {
  if (!confirm('Delete this price?')) return
  try {
    await deletePrice(id, priceId)
    await refreshPrices()
  } catch (e: any) {
    alert(e.data?.message || e.message || 'Failed to delete price')
  }
}

// --- Specs ---
const specError = ref('')

// Add spec
const newSpec = reactive({ spec_type_id: null as number | null, value: '' })

async function onAddSpec() {
  specError.value = ''
  if (!newSpec.spec_type_id || !newSpec.value) {
    specError.value = 'Spec type and value are required.'
    return
  }
  try {
    await createSpec(id, { spec_type_id: newSpec.spec_type_id, value: newSpec.value })
    newSpec.spec_type_id = null
    newSpec.value = ''
    await refreshSpecs()
  } catch (e: any) {
    specError.value = e.data?.message || e.data?.errors?.spec_type_id || e.message || 'Failed to add spec'
  }
}

// Edit spec
const editingSpecId = ref<number | null>(null)
const editSpecForm = reactive({ spec_type_id: 0, value: '' })

function onEditSpec(spec: ProductSpec) {
  editingSpecId.value = spec.id
  editSpecForm.spec_type_id = spec.spec_type_id
  editSpecForm.value = spec.value
}

async function onSaveSpec(specId: number) {
  specError.value = ''
  try {
    const original = specs.value?.find((s) => s.id === specId)
    const payload: Record<string, any> = {}
    if (editSpecForm.spec_type_id !== original?.spec_type_id) payload.spec_type_id = editSpecForm.spec_type_id
    if (editSpecForm.value !== original?.value) payload.value = editSpecForm.value

    if (Object.keys(payload).length) {
      await updateSpec(id, specId, payload)
    }
    editingSpecId.value = null
    await refreshSpecs()
  } catch (e: any) {
    specError.value = e.data?.message || e.message || 'Failed to update spec'
  }
}

// Delete spec
async function onDeleteSpec(specId: number) {
  if (!confirm('Delete this specification?')) return
  try {
    await deleteSpec(id, specId)
    await refreshSpecs()
  } catch (e: any) {
    alert(e.data?.message || e.message || 'Failed to delete spec')
  }
}

// Delete product
async function onDelete() {
  if (!confirm('Are you sure you want to delete this product?')) return
  try {
    await deleteProduct(id)
    router.push('/products')
  } catch (e: any) {
    alert(e.data?.message || e.message || 'Failed to delete product')
  }
}
</script>
