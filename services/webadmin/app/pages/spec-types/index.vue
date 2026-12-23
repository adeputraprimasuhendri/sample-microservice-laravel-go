<template>
  <div class="px-4 sm:px-6 lg:px-8 py-8">
    <!-- Header -->
    <div class="sm:flex sm:items-start sm:justify-between mb-8">
      <div>
        <h1 class="text-xl font-semibold text-gray-900">Spec Types</h1>
        <p class="mt-1 text-sm text-gray-500">Define specification types for products (e.g. Weight, Color, Material).</p>
      </div>
      <div class="mt-4 sm:mt-0">
        <button type="button" class="inline-flex items-center gap-x-1.5 rounded-lg bg-indigo-600 px-3.5 py-2 text-sm font-semibold text-white shadow-sm hover:bg-indigo-500 transition-colors cursor-pointer" @click="showAdd = !showAdd">
          <svg v-if="!showAdd" class="size-4" viewBox="0 0 20 20" fill="currentColor"><path d="M10.75 4.75a.75.75 0 0 0-1.5 0v4.5h-4.5a.75.75 0 0 0 0 1.5h4.5v4.5a.75.75 0 0 0 1.5 0v-4.5h4.5a.75.75 0 0 0 0-1.5h-4.5v-4.5Z" /></svg>
          {{ showAdd ? 'Cancel' : 'Add Spec Type' }}
        </button>
      </div>
    </div>

    <!-- Add Form Card (collapsible) -->
    <div v-if="showAdd" class="rounded-xl bg-white shadow-sm ring-1 ring-gray-900/5 mb-6">
      <div class="border-b border-gray-100 px-6 py-4">
        <h2 class="text-sm font-semibold text-gray-900">New Spec Type</h2>
        <p class="mt-0.5 text-xs text-gray-500">Define a new specification type for products.</p>
      </div>
      <div class="px-6 py-5">
        <div class="grid grid-cols-1 gap-x-4 gap-y-4 sm:grid-cols-7">
          <div class="sm:col-span-2">
            <label for="new_name" class="block text-xs font-medium text-gray-700 mb-1">Name</label>
            <input id="new_name" v-model="newForm.name" type="text" placeholder="e.g. Weight" class="block w-full rounded-lg bg-white px-3 py-2 text-sm text-gray-900 ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-indigo-600" />
          </div>
          <div class="sm:col-span-2">
            <label for="new_data_type" class="block text-xs font-medium text-gray-700 mb-1">Data Type</label>
            <div class="grid grid-cols-1">
              <select id="new_data_type" v-model="newForm.data_type" class="col-start-1 row-start-1 w-full appearance-none rounded-lg bg-white py-2 pr-8 pl-3 text-sm text-gray-900 ring-1 ring-inset ring-gray-300 focus:ring-2 focus:ring-inset focus:ring-indigo-600">
                <option value="text">text</option>
                <option value="number">number</option>
                <option value="boolean">boolean</option>
              </select>
              <svg viewBox="0 0 16 16" fill="currentColor" aria-hidden="true" class="pointer-events-none col-start-1 row-start-1 mr-2 size-5 self-center justify-self-end text-gray-500 sm:size-4"><path d="M4.22 6.22a.75.75 0 0 1 1.06 0L8 8.94l2.72-2.72a.75.75 0 1 1 1.06 1.06l-3.25 3.25a.75.75 0 0 1-1.06 0L4.22 7.28a.75.75 0 0 1 0-1.06Z" clip-rule="evenodd" fill-rule="evenodd" /></svg>
            </div>
          </div>
          <div class="sm:col-span-2">
            <label for="new_unit" class="block text-xs font-medium text-gray-700 mb-1">Unit</label>
            <input id="new_unit" v-model="newForm.unit" type="text" placeholder="e.g. kg" class="block w-full rounded-lg bg-white px-3 py-2 text-sm text-gray-900 ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-indigo-600" />
          </div>
          <div class="sm:col-span-1 flex items-end">
            <button type="button" class="w-full rounded-lg bg-indigo-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-indigo-500 transition-colors" @click="onAdd">Add</button>
          </div>
        </div>
        <p v-if="formError" class="mt-2 text-xs text-red-600">{{ formError }}</p>
      </div>
    </div>

    <p v-if="status === 'pending'" class="text-sm text-gray-500">Loading...</p>
    <p v-else-if="error" class="text-sm text-red-600">Failed to load spec types: {{ error.message }}</p>

    <template v-else-if="specTypes && specTypes.length">
      <!-- Table Card -->
      <div class="rounded-xl bg-white shadow-sm ring-1 ring-gray-900/5">
        <div class="overflow-x-auto">
          <table class="min-w-full divide-y divide-gray-200">
            <thead class="bg-gray-50/50">
              <tr>
                <th scope="col" class="py-3 pr-3 pl-6 text-left text-xs font-semibold uppercase tracking-wider text-gray-500">Name</th>
                <th scope="col" class="px-3 py-3 text-left text-xs font-semibold uppercase tracking-wider text-gray-500">Data Type</th>
                <th scope="col" class="px-3 py-3 text-left text-xs font-semibold uppercase tracking-wider text-gray-500">Unit</th>
                <th scope="col" class="py-3 pr-6 pl-3"><span class="sr-only">Actions</span></th>
              </tr>
            </thead>
            <tbody class="divide-y divide-gray-100">
              <tr v-for="st in specTypes" :key="st.id" class="hover:bg-gray-50/50 transition-colors">
                <template v-if="editingId === st.id">
                  <td class="py-3 pr-3 pl-6 whitespace-nowrap">
                    <input v-model="editForm.name" type="text" class="block w-full rounded-lg bg-white px-3 py-1.5 text-sm text-gray-900 ring-1 ring-inset ring-gray-300 focus:ring-2 focus:ring-inset focus:ring-indigo-600">
                  </td>
                  <td class="px-3 py-3 whitespace-nowrap">
                    <select v-model="editForm.data_type" class="block w-full rounded-lg bg-white py-1.5 pr-8 pl-3 text-sm text-gray-900 ring-1 ring-inset ring-gray-300 focus:ring-2 focus:ring-inset focus:ring-indigo-600">
                      <option value="text">text</option>
                      <option value="number">number</option>
                      <option value="boolean">boolean</option>
                    </select>
                  </td>
                  <td class="px-3 py-3 whitespace-nowrap">
                    <input v-model="editForm.unit" type="text" placeholder="optional" class="block w-24 rounded-lg bg-white px-3 py-1.5 text-sm text-gray-900 ring-1 ring-inset ring-gray-300 focus:ring-2 focus:ring-inset focus:ring-indigo-600">
                  </td>
                  <td class="py-3 pr-6 pl-3 text-right whitespace-nowrap">
                    <button type="button" class="text-xs font-semibold text-indigo-600 hover:text-indigo-500 cursor-pointer" @click="onSave(st.id)">Save</button>
                    <span class="mx-2 text-gray-200">|</span>
                    <button type="button" class="text-xs font-semibold text-gray-500 hover:text-gray-700 cursor-pointer" @click="editingId = null">Cancel</button>
                  </td>
                </template>
                <template v-else>
                  <td class="py-3 pr-3 pl-6 text-sm font-medium whitespace-nowrap text-gray-900">{{ st.name }}</td>
                  <td class="px-3 py-3 text-sm whitespace-nowrap">
                    <span class="inline-flex items-center rounded-md px-2 py-0.5 text-xs font-medium ring-1 ring-inset" :class="{
                      'bg-blue-50 text-blue-700 ring-blue-700/10': st.data_type === 'text',
                      'bg-amber-50 text-amber-700 ring-amber-700/10': st.data_type === 'number',
                      'bg-purple-50 text-purple-700 ring-purple-700/10': st.data_type === 'boolean',
                    }">{{ st.data_type }}</span>
                  </td>
                  <td class="px-3 py-3 text-sm whitespace-nowrap text-gray-500 font-mono">{{ st.unit || '-' }}</td>
                  <td class="py-3 pr-6 pl-3 text-right text-sm whitespace-nowrap">
                    <button type="button" class="text-xs font-semibold text-indigo-600 hover:text-indigo-500 cursor-pointer" @click="onEdit(st)">Edit</button>
                    <span class="mx-2 text-gray-200">|</span>
                    <button type="button" class="text-xs font-semibold text-red-600 hover:text-red-500 cursor-pointer" @click="onDelete(st.id)">Delete</button>
                  </td>
                </template>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
    </template>

    <!-- Empty State -->
    <div v-else class="rounded-xl bg-white shadow-sm ring-1 ring-gray-900/5 px-6 py-16 text-center">
      <svg class="mx-auto size-12 text-gray-300" viewBox="0 0 20 20" fill="currentColor"><path fill-rule="evenodd" d="M6 3.75A2.75 2.75 0 0 1 8.75 1h2.5A2.75 2.75 0 0 1 14 3.75v.443c.572.055 1.14.122 1.706.2C17.053 4.582 18 5.75 18 7.07v3.469c0 1.126-.694 2.191-1.83 2.54-1.952.599-4.024.921-6.17.921s-4.219-.322-6.17-.921C2.694 12.73 2 11.665 2 10.539V7.07c0-1.321.947-2.489 2.294-2.676A41.047 41.047 0 0 1 6 4.193V3.75Zm6.5 0v.325a41.622 41.622 0 0 0-5 0V3.75c0-.69.56-1.25 1.25-1.25h2.5c.69 0 1.25.56 1.25 1.25ZM10 10a1 1 0 0 0-1 1v.01a1 1 0 0 0 1 1h.01a1 1 0 0 0 1-1V11a1 1 0 0 0-1-1H10Z" clip-rule="evenodd" /><path d="M3 15.055v-.684c.126.053.255.1.39.142 2.092.642 4.313.987 6.61.987 2.297 0 4.518-.345 6.61-.987.135-.041.264-.089.39-.142v.684c0 1.347-.985 2.53-2.363 2.686a41.454 41.454 0 0 1-9.274 0C3.985 17.585 3 16.402 3 15.055Z" /></svg>
      <p class="mt-3 text-sm font-medium text-gray-900">No spec types yet</p>
      <p class="mt-1 text-xs text-gray-500">Click "Add Spec Type" to define your first specification type.</p>
    </div>
  </div>
</template>

<script setup lang="ts">
import type { SpecType } from '~/composables/useProducts'

const { getSpecTypes, createSpecType, updateSpecType, deleteSpecType } = useSpecTypes()
const { data: specTypes, error, status, refresh } = await getSpecTypes()

const formError = ref('')
const showAdd = ref(false)

// Add
const newForm = reactive({ name: '', data_type: 'text' as 'text' | 'number' | 'boolean', unit: '' })

async function onAdd() {
  formError.value = ''
  if (!newForm.name) {
    formError.value = 'Name is required.'
    return
  }
  try {
    const payload: any = { name: newForm.name, data_type: newForm.data_type }
    if (newForm.unit) payload.unit = newForm.unit
    await createSpecType(payload)
    newForm.name = ''
    newForm.data_type = 'text'
    newForm.unit = ''
    showAdd.value = false
    await refresh()
  } catch (e: any) {
    formError.value = e.data?.message || e.data?.errors?.name || e.message || 'Failed to create spec type'
  }
}

// Edit
const editingId = ref<number | null>(null)
const editForm = reactive({ name: '', data_type: 'text' as 'text' | 'number' | 'boolean', unit: '' })

function onEdit(st: SpecType) {
  editingId.value = st.id
  editForm.name = st.name
  editForm.data_type = st.data_type
  editForm.unit = st.unit || ''
}

async function onSave(id: number) {
  formError.value = ''
  try {
    const original = specTypes.value?.find((s) => s.id === id)
    const payload: Record<string, any> = {}
    if (editForm.name !== original?.name) payload.name = editForm.name
    if (editForm.data_type !== original?.data_type) payload.data_type = editForm.data_type
    const newUnit = editForm.unit || null
    if (newUnit !== (original?.unit || null)) payload.unit = newUnit

    if (Object.keys(payload).length) {
      await updateSpecType(id, payload)
    }
    editingId.value = null
    await refresh()
  } catch (e: any) {
    formError.value = e.data?.message || e.message || 'Failed to update spec type'
  }
}

// Delete
async function onDelete(id: number) {
  if (!confirm('Delete this spec type?')) return
  try {
    await deleteSpecType(id)
    await refresh()
  } catch (e: any) {
    alert(e.data?.message || e.message || 'Failed to delete spec type')
  }
}
</script>
