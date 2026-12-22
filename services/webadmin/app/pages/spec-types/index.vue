<template>
  <div>
    <h1>Spec Types</h1>

    <p v-if="status === 'pending'">Loading...</p>
    <p v-else-if="error">Failed to load spec types: {{ error.message }}</p>

    <template v-else>
      <table v-if="specTypes && specTypes.length" style="width: 100%; border-collapse: collapse; margin-bottom: 1.5rem;">
        <thead>
          <tr>
            <th style="text-align: left; padding: 0.5rem; border-bottom: 2px solid #ddd;">Name</th>
            <th style="text-align: left; padding: 0.5rem; border-bottom: 2px solid #ddd;">Data Type</th>
            <th style="text-align: left; padding: 0.5rem; border-bottom: 2px solid #ddd;">Unit</th>
            <th style="text-align: right; padding: 0.5rem; border-bottom: 2px solid #ddd;">Actions</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="st in specTypes" :key="st.id">
            <template v-if="editingId === st.id">
              <td style="padding: 0.5rem; border-bottom: 1px solid #eee;">
                <input v-model="editForm.name" type="text" style="width: 100%; padding: 0.25rem;">
              </td>
              <td style="padding: 0.5rem; border-bottom: 1px solid #eee;">
                <select v-model="editForm.data_type" style="padding: 0.25rem;">
                  <option value="text">text</option>
                  <option value="number">number</option>
                  <option value="boolean">boolean</option>
                </select>
              </td>
              <td style="padding: 0.5rem; border-bottom: 1px solid #eee;">
                <input v-model="editForm.unit" type="text" placeholder="optional" style="width: 100%; padding: 0.25rem;">
              </td>
              <td style="padding: 0.5rem; border-bottom: 1px solid #eee; text-align: right;">
                <button type="button" @click="onSave(st.id)">Save</button>
                &nbsp;
                <button type="button" @click="editingId = null">Cancel</button>
              </td>
            </template>
            <template v-else>
              <td style="padding: 0.5rem; border-bottom: 1px solid #eee;">{{ st.name }}</td>
              <td style="padding: 0.5rem; border-bottom: 1px solid #eee;">{{ st.data_type }}</td>
              <td style="padding: 0.5rem; border-bottom: 1px solid #eee; color: #666;">{{ st.unit || '-' }}</td>
              <td style="padding: 0.5rem; border-bottom: 1px solid #eee; text-align: right;">
                <button type="button" @click="onEdit(st)">Edit</button>
                &nbsp;
                <button type="button" @click="onDelete(st.id)">Delete</button>
              </td>
            </template>
          </tr>
        </tbody>
      </table>
      <p v-else style="color: #999; margin-bottom: 1.5rem;">No spec types yet.</p>
    </template>

    <!-- Add Form -->
    <div style="border: 1px solid #ddd; padding: 1rem;">
      <strong>Add Spec Type</strong>
      <div style="display: flex; gap: 0.5rem; margin-top: 0.5rem; align-items: flex-end; flex-wrap: wrap;">
        <div>
          <label style="font-size: 0.85rem;">Name</label><br>
          <input v-model="newForm.name" type="text" placeholder="e.g. Weight" style="padding: 0.25rem;">
        </div>
        <div>
          <label style="font-size: 0.85rem;">Data Type</label><br>
          <select v-model="newForm.data_type" style="padding: 0.25rem;">
            <option value="text">text</option>
            <option value="number">number</option>
            <option value="boolean">boolean</option>
          </select>
        </div>
        <div>
          <label style="font-size: 0.85rem;">Unit</label><br>
          <input v-model="newForm.unit" type="text" placeholder="e.g. kg" style="width: 5rem; padding: 0.25rem;">
        </div>
        <button type="button" @click="onAdd">Add</button>
      </div>
      <p v-if="formError" style="color: red; margin: 0.25rem 0 0; font-size: 0.85rem;">{{ formError }}</p>
    </div>
  </div>
</template>

<script setup lang="ts">
import type { SpecType } from '~/composables/useProducts'

const { getSpecTypes, createSpecType, updateSpecType, deleteSpecType } = useSpecTypes()
const { data: specTypes, error, status, refresh } = await getSpecTypes()

const formError = ref('')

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
