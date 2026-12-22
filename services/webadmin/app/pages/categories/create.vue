<template>
  <div>
    <h1>New Category</h1>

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
      </div>

      <div style="display: flex; gap: 1rem;">
        <button type="submit" :disabled="submitting">
          {{ submitting ? 'Creating...' : 'Create Category' }}
        </button>
        <NuxtLink to="/categories">Cancel</NuxtLink>
      </div>
    </form>
  </div>
</template>

<script setup lang="ts">
const router = useRouter()
const { getTree, createCategory } = useCategories()
const { data: tree } = await getTree()

const form = reactive({
  name: '',
  slug: '',
  parent_id: null as number | null,
  sort_order: 0,
})

const errors = reactive<Record<string, string>>({})
const submitting = ref(false)

watch(() => form.name, (name) => {
  form.slug = name
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, '-')
    .replace(/^-|-$/g, '')
})

async function onSubmit() {
  submitting.value = true
  Object.keys(errors).forEach((k) => delete errors[k])

  try {
    const payload: any = { name: form.name, slug: form.slug }
    if (form.parent_id !== null) payload.parent_id = form.parent_id
    if (form.sort_order) payload.sort_order = form.sort_order

    const cat = await createCategory(payload)
    router.push(`/categories/${cat.id}`)
  } catch (e: any) {
    if (e.data?.errors) {
      for (const [field, msgs] of Object.entries(e.data.errors)) {
        errors[field] = Array.isArray(msgs) ? msgs[0] : (msgs as string)
      }
    } else {
      alert(e.data?.message || e.message || 'Failed to create category')
    }
  } finally {
    submitting.value = false
  }
}
</script>
