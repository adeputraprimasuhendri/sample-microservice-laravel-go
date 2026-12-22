<template>
  <div>
    <p v-if="status === 'pending'">Loading...</p>
    <p v-else-if="error">Failed to load category: {{ error.message }}</p>

    <template v-else-if="category">
      <nav v-if="ancestors && ancestors.length" style="margin-bottom: 1rem; color: #666;">
        <NuxtLink to="/categories">Categories</NuxtLink>
        <template v-for="ancestor in ancestors" :key="ancestor.id">
          &nbsp;/&nbsp;
          <NuxtLink :to="`/categories/${ancestor.id}`">{{ ancestor.name }}</NuxtLink>
        </template>
      </nav>

      <div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 1rem;">
        <h1>{{ category.name }}</h1>
        <div style="display: flex; gap: 1rem;">
          <NuxtLink :to="`/categories/${category.id}/edit`">Edit</NuxtLink>
          <button type="button" style="cursor: pointer;" @click="onDelete">Delete</button>
        </div>
      </div>

      <table style="border-collapse: collapse;">
        <tr>
          <th style="text-align: left; padding: 0.5rem; border-bottom: 1px solid #ddd;">Slug</th>
          <td style="padding: 0.5rem; border-bottom: 1px solid #ddd;">{{ category.slug }}</td>
        </tr>
        <tr>
          <th style="text-align: left; padding: 0.5rem; border-bottom: 1px solid #ddd;">Parent ID</th>
          <td style="padding: 0.5rem; border-bottom: 1px solid #ddd;">
            <NuxtLink v-if="category.parent_id" :to="`/categories/${category.parent_id}`">
              {{ category.parent_id }}
            </NuxtLink>
            <span v-else>None (root)</span>
          </td>
        </tr>
        <tr>
          <th style="text-align: left; padding: 0.5rem; border-bottom: 1px solid #ddd;">Sort Order</th>
          <td style="padding: 0.5rem; border-bottom: 1px solid #ddd;">{{ category.sort_order }}</td>
        </tr>
        <tr>
          <th style="text-align: left; padding: 0.5rem; border-bottom: 1px solid #ddd;">Created</th>
          <td style="padding: 0.5rem; border-bottom: 1px solid #ddd;">{{ new Date(category.created_at).toLocaleString() }}</td>
        </tr>
        <tr>
          <th style="text-align: left; padding: 0.5rem; border-bottom: 1px solid #ddd;">Updated</th>
          <td style="padding: 0.5rem; border-bottom: 1px solid #ddd;">{{ new Date(category.updated_at).toLocaleString() }}</td>
        </tr>
      </table>

      <div v-if="category.children && category.children.length" style="margin-top: 2rem;">
        <h2>Children</h2>
        <ul>
          <li v-for="child in category.children" :key="child.id">
            <NuxtLink :to="`/categories/${child.id}`">{{ child.name }}</NuxtLink>
            <span style="color: #666;"> ({{ child.slug }})</span>
          </li>
        </ul>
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
