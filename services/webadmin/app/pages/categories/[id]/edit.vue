<template>
  <div>
    <p v-if="catStatus === 'pending'">Loading...</p>
    <p v-else-if="catError">Failed to load category: {{ catError.message }}</p>

    <template v-else-if="category">
      <h1>Edit: {{ category.name }}</h1>

      <form @submit.prevent="onSubmit">
        <div style="margin-bottom: 1rem;">
          <label>Name</label><br>
          <input v-model="form.name" type="text" required style="width: 100%; padding: 0.5rem;">
          <p v-if="errors.name" style="color: red; margin: 0.25rem 0 0;">{{ errors.name }}</p>
        </div>

        <div style="margin-bottom: 1rem;">
          <label>Slug</label><br>
          <input v-model="form.slug" type="text" required style="width: 100%; padding: 0.5rem;">
          <p v-if="errors.slug" style="color: red; margin: 0.25rem 0 0;">{{ errors.slug }}</p>
        </div>

        <div style="margin-bottom: 1rem;">
          <label>Parent</label><br>
          <select v-model="form.parent_id" style="width: 100%; padding: 0.5rem;">
            <option :value="null">-- None (root) --</option>
            <template v-if="tree">
              <CategorySelectOptions :nodes="tree" :depth="0" />
            </template>
          </select>
          <p v-if="errors.parent_id" style="color: red; margin: 0.25rem 0 0;">{{ errors.parent_id }}</p>
        </div>

        <div style="margin-bottom: 1rem;">
          <label>Sort Order</label><br>
          <input v-model.number="form.sort_order" type="number" min="0" style="width: 100%; padding: 0.5rem;">
          <p v-if="errors.sort_order" style="color: red; margin: 0.25rem 0 0;">{{ errors.sort_order }}</p>
        </div>

        <div style="display: flex; gap: 1rem;">
          <button type="submit" :disabled="submitting">
            {{ submitting ? 'Saving...' : 'Save Changes' }}
          </button>
          <NuxtLink :to="`/categories/${category.id}`">Cancel</NuxtLink>
        </div>
      </form>
    </template>
  </div>
</template>

<script setup lang="ts">
const route = useRoute()
const router = useRouter()
const { getCategory, getTree, updateCategory } = useCategories()

const id = Number(route.params.id)
const { data: category, error: catError, status: catStatus } = await getCategory(id)
const { data: tree } = await getTree()

const form = reactive({
  name: category.value?.name ?? '',
  slug: category.value?.slug ?? '',
  parent_id: category.value?.parent_id ?? null,
  sort_order: category.value?.sort_order ?? 0,
})

const errors = reactive<Record<string, string>>({})
const submitting = ref(false)

async function onSubmit() {
  submitting.value = true
  Object.keys(errors).forEach((k) => delete errors[k])

  try {
    const payload: Record<string, any> = {}
    if (form.name !== category.value?.name) payload.name = form.name
    if (form.slug !== category.value?.slug) payload.slug = form.slug
    if (form.parent_id !== category.value?.parent_id) payload.parent_id = form.parent_id
    if (form.sort_order !== category.value?.sort_order) payload.sort_order = form.sort_order

    if (Object.keys(payload).length === 0) {
      router.push(`/categories/${id}`)
      return
    }

    await updateCategory(id, payload)
    router.push(`/categories/${id}`)
  } catch (e: any) {
    if (e.data?.errors) {
      for (const [field, msgs] of Object.entries(e.data.errors)) {
        errors[field] = Array.isArray(msgs) ? msgs[0] : (msgs as string)
      }
    } else {
      alert(e.data?.message || e.message || 'Failed to update category')
    }
  } finally {
    submitting.value = false
  }
}
</script>
