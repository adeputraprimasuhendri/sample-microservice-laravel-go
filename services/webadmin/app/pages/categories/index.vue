<template>
  <div>
    <div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 1rem;">
      <h1>Categories</h1>
      <NuxtLink to="/categories/create">+ New Category</NuxtLink>
    </div>

    <p v-if="status === 'pending'">Loading...</p>
    <p v-else-if="error">Failed to load categories: {{ error.message }}</p>

    <template v-else-if="tree && tree.length">
      <table style="width: 100%; border-collapse: collapse;">
        <thead>
          <tr>
            <th style="text-align: left; padding: 0.5rem; border-bottom: 2px solid #ddd;">Name</th>
            <th style="text-align: left; padding: 0.5rem; border-bottom: 2px solid #ddd;">Slug</th>
            <th style="text-align: left; padding: 0.5rem; border-bottom: 2px solid #ddd;">Sort Order</th>
            <th style="text-align: right; padding: 0.5rem; border-bottom: 2px solid #ddd;">Actions</th>
          </tr>
        </thead>
        <tbody>
          <template v-for="node in tree" :key="node.id">
            <CategoryTreeRow :node="node" :depth="0" @deleted="refresh" />
          </template>
        </tbody>
      </table>
    </template>

    <p v-else>No categories yet.</p>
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
