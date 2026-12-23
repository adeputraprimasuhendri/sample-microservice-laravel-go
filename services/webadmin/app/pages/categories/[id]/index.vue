<template>
  <div class="px-4 sm:px-6 lg:px-8 py-8">
    <p v-if="status === 'pending'" class="text-sm text-gray-500">Loading...</p>
    <p v-else-if="error" class="text-sm text-red-600">Failed to load category: {{ error.message }}</p>

    <template v-else-if="category">
      <!-- Breadcrumb -->
      <nav class="mb-6">
        <ol class="flex items-center gap-x-2 text-sm text-gray-500">
          <li><NuxtLink to="/categories" class="hover:text-gray-700">Categories</NuxtLink></li>
          <template v-if="ancestors && ancestors.length">
            <template v-for="ancestor in ancestors" :key="ancestor.id">
              <li><svg class="size-4 shrink-0 text-gray-400" viewBox="0 0 20 20" fill="currentColor"><path fill-rule="evenodd" d="M8.22 5.22a.75.75 0 0 1 1.06 0l4.25 4.25a.75.75 0 0 1 0 1.06l-4.25 4.25a.75.75 0 0 1-1.06-1.06L11.94 10 8.22 6.28a.75.75 0 0 1 0-1.06Z" clip-rule="evenodd" /></svg></li>
              <li><NuxtLink :to="`/categories/${ancestor.id}`" class="hover:text-gray-700">{{ ancestor.name }}</NuxtLink></li>
            </template>
          </template>
          <li><svg class="size-4 shrink-0 text-gray-400" viewBox="0 0 20 20" fill="currentColor"><path fill-rule="evenodd" d="M8.22 5.22a.75.75 0 0 1 1.06 0l4.25 4.25a.75.75 0 0 1 0 1.06l-4.25 4.25a.75.75 0 0 1-1.06-1.06L11.94 10 8.22 6.28a.75.75 0 0 1 0-1.06Z" clip-rule="evenodd" /></svg></li>
          <li class="text-gray-900 font-medium">{{ category.name }}</li>
        </ol>
      </nav>

      <!-- Header Card -->
      <div class="rounded-xl bg-white shadow-sm ring-1 ring-gray-900/5 p-6 mb-8">
        <div class="sm:flex sm:items-start sm:justify-between">
          <div class="flex items-start gap-x-5">
            <div class="size-16 flex-none rounded-xl bg-gradient-to-br from-indigo-500 to-purple-600 flex items-center justify-center text-xl font-bold text-white uppercase shadow-lg shadow-indigo-500/25">
              {{ category.name?.charAt(0) }}
            </div>
            <div>
              <h1 class="text-xl font-semibold text-gray-900">{{ category.name }}</h1>
              <div class="mt-1.5 flex flex-wrap items-center gap-x-3 gap-y-1">
                <span class="inline-flex items-center rounded-md bg-gray-50 px-2 py-0.5 text-xs font-medium text-gray-600 ring-1 ring-inset ring-gray-500/10 font-mono">{{ category.slug }}</span>
                <span class="inline-flex items-center rounded-md bg-indigo-50 px-2 py-0.5 text-xs font-medium text-indigo-700 ring-1 ring-inset ring-indigo-700/10">Sort: {{ category.sort_order }}</span>
              </div>
            </div>
          </div>
          <div class="mt-4 sm:mt-0 flex items-center gap-x-3">
            <NuxtLink :to="`/categories/${category.id}/edit`" class="inline-flex items-center gap-x-1.5 rounded-lg bg-white px-3.5 py-2 text-sm font-semibold text-gray-700 shadow-sm ring-1 ring-inset ring-gray-300 hover:bg-gray-50 transition-colors">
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

      <!-- Details Card -->
      <div class="rounded-xl bg-white shadow-sm ring-1 ring-gray-900/5 mb-8">
        <div class="border-b border-gray-100 px-6 py-4">
          <h2 class="text-sm font-semibold text-gray-900">Category Details</h2>
        </div>
        <dl class="divide-y divide-gray-100 px-6">
          <div class="py-3.5 sm:grid sm:grid-cols-3 sm:gap-4">
            <dt class="text-sm font-medium text-gray-500">Slug</dt>
            <dd class="mt-1 text-sm text-gray-900 sm:col-span-2 sm:mt-0 font-mono">{{ category.slug }}</dd>
          </div>
          <div class="py-3.5 sm:grid sm:grid-cols-3 sm:gap-4">
            <dt class="text-sm font-medium text-gray-500">Parent</dt>
            <dd class="mt-1 text-sm sm:col-span-2 sm:mt-0">
              <NuxtLink v-if="category.parent_id" :to="`/categories/${category.parent_id}`" class="text-indigo-600 hover:text-indigo-500 font-medium">
                {{ category.parent_id }}
              </NuxtLink>
              <span v-else class="text-gray-400">None (root)</span>
            </dd>
          </div>
          <div class="py-3.5 sm:grid sm:grid-cols-3 sm:gap-4">
            <dt class="text-sm font-medium text-gray-500">Sort Order</dt>
            <dd class="mt-1 text-sm text-gray-900 sm:col-span-2 sm:mt-0 font-semibold">{{ category.sort_order }}</dd>
          </div>
          <div class="py-3.5 sm:grid sm:grid-cols-3 sm:gap-4">
            <dt class="text-sm font-medium text-gray-500">Created</dt>
            <dd class="mt-1 text-sm text-gray-900 sm:col-span-2 sm:mt-0">{{ new Date(category.created_at).toLocaleString() }}</dd>
          </div>
          <div class="py-3.5 sm:grid sm:grid-cols-3 sm:gap-4">
            <dt class="text-sm font-medium text-gray-500">Updated</dt>
            <dd class="mt-1 text-sm text-gray-900 sm:col-span-2 sm:mt-0">{{ new Date(category.updated_at).toLocaleString() }}</dd>
          </div>
        </dl>
      </div>

      <!-- Children Card -->
      <div class="rounded-xl bg-white shadow-sm ring-1 ring-gray-900/5 mb-8">
        <div class="border-b border-gray-100 px-6 py-4">
          <h2 class="text-sm font-semibold text-gray-900">Children</h2>
          <p class="mt-0.5 text-xs text-gray-500">{{ category.children?.length || 0 }} subcategories</p>
        </div>
        <div v-if="category.children && category.children.length" class="overflow-x-auto">
          <table class="min-w-full divide-y divide-gray-200">
            <thead class="bg-gray-50/50">
              <tr>
                <th scope="col" class="py-3 pr-3 pl-6 text-left text-xs font-semibold uppercase tracking-wider text-gray-500">Name</th>
                <th scope="col" class="px-3 py-3 text-left text-xs font-semibold uppercase tracking-wider text-gray-500">Slug</th>
                <th scope="col" class="py-3 pr-6 pl-3"><span class="sr-only">View</span></th>
              </tr>
            </thead>
            <tbody class="divide-y divide-gray-100">
              <tr v-for="child in category.children" :key="child.id" class="hover:bg-gray-50/50 transition-colors">
                <td class="py-3 pr-3 pl-6 text-sm font-medium whitespace-nowrap">
                  <NuxtLink :to="`/categories/${child.id}`" class="text-indigo-600 hover:text-indigo-500">{{ child.name }}</NuxtLink>
                </td>
                <td class="px-3 py-3 text-sm whitespace-nowrap text-gray-500 font-mono">{{ child.slug }}</td>
                <td class="py-3 pr-6 pl-3 text-right text-sm whitespace-nowrap">
                  <NuxtLink :to="`/categories/${child.id}`" class="text-xs font-semibold text-indigo-600 hover:text-indigo-500">View</NuxtLink>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
        <div v-else class="px-6 py-10 text-center">
          <svg class="mx-auto size-10 text-gray-300" viewBox="0 0 20 20" fill="currentColor"><path fill-rule="evenodd" d="M2 3.5A1.5 1.5 0 0 1 3.5 2h9A1.5 1.5 0 0 1 14 3.5v11.75A2.75 2.75 0 0 0 16.75 18h-12A2.75 2.75 0 0 1 2 15.25V3.5Zm3.75 7a.75.75 0 0 0 0 1.5h4.5a.75.75 0 0 0 0-1.5h-4.5Zm0 3a.75.75 0 0 0 0 1.5h4.5a.75.75 0 0 0 0-1.5h-4.5ZM5 5.75A.75.75 0 0 1 5.75 5h4.5a.75.75 0 0 1 .75.75v2.5a.75.75 0 0 1-.75.75h-4.5A.75.75 0 0 1 5 8.25v-2.5Z" clip-rule="evenodd" /><path d="M16.5 6.5h-1v8.25a1.25 1.25 0 1 0 2.5 0V8a1.5 1.5 0 0 0-1.5-1.5Z" /></svg>
          <p class="mt-2 text-sm text-gray-500">No subcategories</p>
          <p class="text-xs text-gray-400">This category has no children.</p>
        </div>
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
const route = useRoute()
const router = useRouter()
const { getCategory, getAncestors, deleteCategory } = useCategories()

const id = Number(route.params.id)
const { data: category, error, status } = await getCategory(id)
const { data: ancestors } = await getAncestors(id)

async function onDelete() {
  if (!confirm('Are you sure you want to delete this category?')) return
  try {
    await deleteCategory(id)
    router.push('/categories')
  } catch (e: any) {
    alert(e.data?.message || e.message || 'Failed to delete category')
  }
}
</script>
