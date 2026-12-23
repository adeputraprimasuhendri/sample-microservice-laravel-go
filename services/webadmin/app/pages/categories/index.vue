<template>
  <div class="px-4 sm:px-6 lg:px-8 py-8">
    <!-- Header -->
    <div class="sm:flex sm:items-start sm:justify-between mb-8">
      <div>
        <h1 class="text-xl font-semibold text-gray-900">Categories</h1>
        <p class="mt-1 text-sm text-gray-500">Manage your product category hierarchy.</p>
      </div>
      <div class="mt-4 sm:mt-0">
        <NuxtLink to="/categories/create" class="inline-flex items-center gap-x-1.5 rounded-lg bg-indigo-600 px-3.5 py-2 text-sm font-semibold text-white shadow-sm hover:bg-indigo-500 transition-colors">
          <svg class="size-4" viewBox="0 0 20 20" fill="currentColor"><path d="M10.75 4.75a.75.75 0 0 0-1.5 0v4.5h-4.5a.75.75 0 0 0 0 1.5h4.5v4.5a.75.75 0 0 0 1.5 0v-4.5h4.5a.75.75 0 0 0 0-1.5h-4.5v-4.5Z" /></svg>
          New Category
        </NuxtLink>
      </div>
    </div>

    <p v-if="status === 'pending'" class="text-sm text-gray-500">Loading...</p>
    <p v-else-if="error" class="text-sm text-red-600">Failed to load categories: {{ error.message }}</p>

    <template v-else-if="tree && tree.length">
      <!-- Tree Card -->
      <div class="rounded-xl bg-white shadow-sm ring-1 ring-gray-900/5">
        <div class="border-b border-gray-100 px-6 py-4">
          <h2 class="text-sm font-semibold text-gray-900">Category Tree</h2>
          <p class="mt-0.5 text-xs text-gray-500">Hierarchical view of all categories.</p>
        </div>
        <ul role="list" class="divide-y divide-gray-100">
          <template v-for="node in tree" :key="node.id">
            <CategoryTreeRow :node="node" :depth="0" @deleted="refresh" />
          </template>
        </ul>
      </div>
    </template>

    <!-- Empty State -->
    <div v-else class="rounded-xl bg-white shadow-sm ring-1 ring-gray-900/5 px-6 py-16 text-center">
      <svg class="mx-auto size-12 text-gray-300" viewBox="0 0 20 20" fill="currentColor"><path fill-rule="evenodd" d="M2 3.5A1.5 1.5 0 0 1 3.5 2h9A1.5 1.5 0 0 1 14 3.5v11.75A2.75 2.75 0 0 0 16.75 18h-12A2.75 2.75 0 0 1 2 15.25V3.5Zm3.75 7a.75.75 0 0 0 0 1.5h4.5a.75.75 0 0 0 0-1.5h-4.5Zm0 3a.75.75 0 0 0 0 1.5h4.5a.75.75 0 0 0 0-1.5h-4.5ZM5 5.75A.75.75 0 0 1 5.75 5h4.5a.75.75 0 0 1 .75.75v2.5a.75.75 0 0 1-.75.75h-4.5A.75.75 0 0 1 5 8.25v-2.5Z" clip-rule="evenodd" /><path d="M16.5 6.5h-1v8.25a1.25 1.25 0 1 0 2.5 0V8a1.5 1.5 0 0 0-1.5-1.5Z" /></svg>
      <p class="mt-3 text-sm font-medium text-gray-900">No categories yet</p>
      <p class="mt-1 text-xs text-gray-500">Get started by creating your first category.</p>
    </div>
  </div>
</template>

<script setup lang="ts">
const { getTree, deleteCategory } = useCategories()
const { data: tree, error, status, refresh } = await getTree()

provide('deleteCategory', async (id: number) => {
  if (!confirm('Are you sure you want to delete this category?')) return
  try {
    await deleteCategory(id)
    await refresh()
  } catch (e: any) {
    alert(e.data?.message || e.message || 'Failed to delete category')
  }
})
</script>
