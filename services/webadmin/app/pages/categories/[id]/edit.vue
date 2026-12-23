<template>
  <div class="px-4 sm:px-6 lg:px-8 py-8">
    <p v-if="catStatus === 'pending'" class="text-sm text-gray-500">Loading...</p>
    <p v-else-if="catError" class="text-sm text-red-600">Failed to load category: {{ catError.message }}</p>

    <template v-else-if="category">
      <!-- Breadcrumb -->
      <nav class="mb-6">
        <ol class="flex items-center gap-x-2 text-sm text-gray-500">
          <li><NuxtLink to="/categories" class="hover:text-gray-700">Categories</NuxtLink></li>
          <li><svg class="size-4 shrink-0 text-gray-400" viewBox="0 0 20 20" fill="currentColor"><path fill-rule="evenodd" d="M8.22 5.22a.75.75 0 0 1 1.06 0l4.25 4.25a.75.75 0 0 1 0 1.06l-4.25 4.25a.75.75 0 0 1-1.06-1.06L11.94 10 8.22 6.28a.75.75 0 0 1 0-1.06Z" clip-rule="evenodd" /></svg></li>
          <li><NuxtLink :to="`/categories/${category.id}`" class="hover:text-gray-700">{{ category.name }}</NuxtLink></li>
          <li><svg class="size-4 shrink-0 text-gray-400" viewBox="0 0 20 20" fill="currentColor"><path fill-rule="evenodd" d="M8.22 5.22a.75.75 0 0 1 1.06 0l4.25 4.25a.75.75 0 0 1 0 1.06l-4.25 4.25a.75.75 0 0 1-1.06-1.06L11.94 10 8.22 6.28a.75.75 0 0 1 0-1.06Z" clip-rule="evenodd" /></svg></li>
          <li class="text-gray-900 font-medium">Edit</li>
        </ol>
      </nav>

      <form @submit.prevent="onSubmit">
        <!-- Category Details Card -->
        <div class="rounded-xl bg-white shadow-sm ring-1 ring-gray-900/5 mb-8">
          <div class="border-b border-gray-100 px-6 py-4">
            <h2 class="text-sm font-semibold text-gray-900">Edit: {{ category.name }}</h2>
            <p class="mt-0.5 text-xs text-gray-500">Update category details.</p>
          </div>
          <div class="px-6 py-5">
            <div class="grid grid-cols-1 gap-x-6 gap-y-5 sm:grid-cols-6">
              <div class="sm:col-span-4">
                <label for="name" class="block text-xs font-medium text-gray-700 mb-1">Name</label>
                <input id="name" v-model="form.name" type="text" required class="block w-full rounded-lg bg-white px-3 py-2 text-sm text-gray-900 ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-indigo-600" />
                <p v-if="errors.name" class="mt-1 text-xs text-red-600">{{ errors.name }}</p>
              </div>

              <div class="sm:col-span-4">
                <label for="slug" class="block text-xs font-medium text-gray-700 mb-1">Slug</label>
                <div class="flex items-center rounded-lg ring-1 ring-inset ring-gray-300 focus-within:ring-2 focus-within:ring-inset focus-within:ring-indigo-600">
                  <div class="shrink-0 pl-3 text-sm text-gray-500 select-none">categories/</div>
                  <input id="slug" v-model="form.slug" type="text" required class="block min-w-0 grow bg-transparent py-2 pr-3 pl-1 text-sm text-gray-900 placeholder:text-gray-400 focus:outline-none" />
                </div>
                <p v-if="errors.slug" class="mt-1 text-xs text-red-600">{{ errors.slug }}</p>
              </div>

              <div class="sm:col-span-3">
                <label for="parent" class="block text-xs font-medium text-gray-700 mb-1">Parent</label>
                <div class="grid grid-cols-1">
                  <select id="parent" v-model="form.parent_id" class="col-start-1 row-start-1 w-full appearance-none rounded-lg bg-white py-2 pr-8 pl-3 text-sm text-gray-900 ring-1 ring-inset ring-gray-300 focus:ring-2 focus:ring-inset focus:ring-indigo-600">
                    <option :value="null">-- None (root) --</option>
                    <template v-if="tree">
                      <CategorySelectOptions :nodes="tree" :depth="0" />
                    </template>
                  </select>
                  <svg viewBox="0 0 16 16" fill="currentColor" aria-hidden="true" class="pointer-events-none col-start-1 row-start-1 mr-2 size-5 self-center justify-self-end text-gray-500 sm:size-4"><path d="M4.22 6.22a.75.75 0 0 1 1.06 0L8 8.94l2.72-2.72a.75.75 0 1 1 1.06 1.06l-3.25 3.25a.75.75 0 0 1-1.06 0L4.22 7.28a.75.75 0 0 1 0-1.06Z" clip-rule="evenodd" fill-rule="evenodd" /></svg>
                </div>
                <p v-if="errors.parent_id" class="mt-1 text-xs text-red-600">{{ errors.parent_id }}</p>
              </div>

              <div class="sm:col-span-2">
                <label for="sort_order" class="block text-xs font-medium text-gray-700 mb-1">Sort Order</label>
                <input id="sort_order" v-model.number="form.sort_order" type="number" min="0" class="block w-full rounded-lg bg-white px-3 py-2 text-sm text-gray-900 ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-indigo-600" />
                <p v-if="errors.sort_order" class="mt-1 text-xs text-red-600">{{ errors.sort_order }}</p>
              </div>
            </div>
          </div>
        </div>

        <!-- Actions -->
        <div class="flex items-center justify-end gap-x-3">
          <NuxtLink :to="`/categories/${category.id}`" class="rounded-lg px-3.5 py-2 text-sm font-semibold text-gray-700 hover:text-gray-900 transition-colors">Cancel</NuxtLink>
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
