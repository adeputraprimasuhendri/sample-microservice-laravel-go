<template>
  <div>
    <p v-if="status === 'pending'">Loading...</p>
    <p v-else-if="error">Failed to load product: {{ error.message }}</p>

    <template v-else-if="product">
      <div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 1rem;">
        <h1>{{ product.name }}</h1>
        <div style="display: flex; gap: 1rem;">
          <NuxtLink :to="`/products/${product.id}/edit`">Edit</NuxtLink>
          <button type="button" style="cursor: pointer;" @click="onDelete">Delete</button>
        </div>
      </div>

      <span
        :style="{
          display: 'inline-block',
          padding: '0.25rem 0.5rem',
          borderRadius: '4px',
          fontSize: '0.85rem',
          background: product.is_active ? '#d4edda' : '#f8d7da',
          color: product.is_active ? '#155724' : '#721c24',
          marginBottom: '1rem',
        }"
      >
        {{ product.is_active ? 'Active' : 'Inactive' }}
      </span>

      <table style="border-collapse: collapse; margin-top: 0.5rem;">
        <tr>
          <th style="text-align: left; padding: 0.5rem; border-bottom: 1px solid #ddd;">Slug</th>
          <td style="padding: 0.5rem; border-bottom: 1px solid #ddd;">{{ product.slug }}</td>
        </tr>
        <tr>
          <th style="text-align: left; padding: 0.5rem; border-bottom: 1px solid #ddd;">SKU</th>
          <td style="padding: 0.5rem; border-bottom: 1px solid #ddd;">{{ product.sku }}</td>
        </tr>
        <tr>
          <th style="text-align: left; padding: 0.5rem; border-bottom: 1px solid #ddd;">Merchant</th>
          <td style="padding: 0.5rem; border-bottom: 1px solid #ddd;">
            <NuxtLink :to="`/merchant-profiles/${product.merchant_id}`">
              {{ merchantProfile?.store_name || product.merchant_id }}
            </NuxtLink>
          </td>
        </tr>
        <tr>
          <th style="text-align: left; padding: 0.5rem; border-bottom: 1px solid #ddd;">Category</th>
          <td style="padding: 0.5rem; border-bottom: 1px solid #ddd;">
            <NuxtLink v-if="product.category" :to="`/categories/${product.category.id}`">
              {{ product.category.name }}
            </NuxtLink>
            <span v-else>{{ product.category_id }}</span>
          </td>
        </tr>
        <tr>
          <th style="text-align: left; padding: 0.5rem; border-bottom: 1px solid #ddd;">Stock Quantity</th>
          <td style="padding: 0.5rem; border-bottom: 1px solid #ddd;">{{ product.stock_quantity }}</td>
        </tr>
        <tr>
          <th style="text-align: left; padding: 0.5rem; border-bottom: 1px solid #ddd;">Created</th>
          <td style="padding: 0.5rem; border-bottom: 1px solid #ddd;">{{ new Date(product.created_at).toLocaleString() }}</td>
        </tr>
        <tr>
          <th style="text-align: left; padding: 0.5rem; border-bottom: 1px solid #ddd;">Updated</th>
          <td style="padding: 0.5rem; border-bottom: 1px solid #ddd;">{{ new Date(product.updated_at).toLocaleString() }}</td>
        </tr>
      </table>

      <div v-if="product.description" style="margin-top: 1.5rem;">
        <h2>Description</h2>
        <p style="white-space: pre-wrap;">{{ product.description }}</p>
      </div>

      <!-- Prices Section -->
      <div style="margin-top: 2rem;">
        <h2>Prices</h2>

        <table v-if="prices && prices.length" style="width: 100%; border-collapse: collapse; margin-bottom: 1rem;">
          <thead>
            <tr>
              <th style="text-align: left; padding: 0.5rem; border-bottom: 2px solid #ddd;">Type</th>
              <th style="text-align: right; padding: 0.5rem; border-bottom: 2px solid #ddd;">Amount</th>
              <th style="text-align: left; padding: 0.5rem; border-bottom: 2px solid #ddd;">Currency</th>
              <th style="text-align: right; padding: 0.5rem; border-bottom: 2px solid #ddd;">Actions</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="price in prices" :key="price.id">
              <template v-if="editingPriceId === price.id">
                <td style="padding: 0.5rem; border-bottom: 1px solid #eee;">
                  <input v-model="editForm.price_type" type="text" style="width: 100%; padding: 0.25rem;">
                </td>
                <td style="padding: 0.5rem; border-bottom: 1px solid #eee;">
                  <input v-model="editForm.amount" type="text" style="width: 100%; padding: 0.25rem; text-align: right;">
                </td>
                <td style="padding: 0.5rem; border-bottom: 1px solid #eee;">
                  <input v-model="editForm.currency" type="text" maxlength="3" style="width: 5rem; padding: 0.25rem;">
                </td>
                <td style="padding: 0.5rem; border-bottom: 1px solid #eee; text-align: right;">
                  <button type="button" @click="onSavePrice(price.id)">Save</button>
                  &nbsp;
                  <button type="button" @click="editingPriceId = null">Cancel</button>
                </td>
              </template>
              <template v-else>
                <td style="padding: 0.5rem; border-bottom: 1px solid #eee;">{{ price.price_type }}</td>
                <td style="padding: 0.5rem; border-bottom: 1px solid #eee; text-align: right;">{{ price.amount }}</td>
                <td style="padding: 0.5rem; border-bottom: 1px solid #eee;">{{ price.currency }}</td>
                <td style="padding: 0.5rem; border-bottom: 1px solid #eee; text-align: right;">
                  <button type="button" @click="onEditPrice(price)">Edit</button>
                  &nbsp;
                  <button type="button" @click="onDeletePrice(price.id)">Delete</button>
                </td>
              </template>
            </tr>
          </tbody>
        </table>
        <p v-else style="color: #999; margin-bottom: 1rem;">No prices yet.</p>

        <!-- Add Price Form -->
        <div style="border: 1px solid #ddd; padding: 1rem;">
          <strong>Add Price</strong>
          <div style="display: flex; gap: 0.5rem; margin-top: 0.5rem; align-items: flex-end; flex-wrap: wrap;">
            <div>
              <label style="font-size: 0.85rem;">Type</label><br>
              <input v-model="newPrice.price_type" type="text" placeholder="e.g. retail" style="padding: 0.25rem;">
            </div>
            <div>
              <label style="font-size: 0.85rem;">Amount</label><br>
              <input v-model="newPrice.amount" type="text" placeholder="0.00" style="padding: 0.25rem;">
            </div>
            <div>
              <label style="font-size: 0.85rem;">Currency</label><br>
              <input v-model="newPrice.currency" type="text" maxlength="3" placeholder="USD" style="width: 5rem; padding: 0.25rem;">
            </div>
            <button type="button" @click="onAddPrice">Add</button>
          </div>
          <p v-if="priceError" style="color: red; margin: 0.25rem 0 0; font-size: 0.85rem;">{{ priceError }}</p>
        </div>
      </div>

      <!-- Specs Section -->
      <div style="margin-top: 2rem;">
        <h2>Specifications</h2>

        <table v-if="specs && specs.length" style="width: 100%; border-collapse: collapse; margin-bottom: 1rem;">
          <thead>
            <tr>
              <th style="text-align: left; padding: 0.5rem; border-bottom: 2px solid #ddd;">Spec Type</th>
              <th style="text-align: left; padding: 0.5rem; border-bottom: 2px solid #ddd;">Value</th>
              <th style="text-align: left; padding: 0.5rem; border-bottom: 2px solid #ddd;">Unit</th>
              <th style="text-align: right; padding: 0.5rem; border-bottom: 2px solid #ddd;">Actions</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="spec in specs" :key="spec.id">
              <template v-if="editingSpecId === spec.id">
                <td style="padding: 0.5rem; border-bottom: 1px solid #eee;">
                  <select v-model="editSpecForm.spec_type_id" style="width: 100%; padding: 0.25rem;">
                    <option v-for="st in specTypes" :key="st.id" :value="st.id">
                      {{ st.name }} ({{ st.data_type }})
                    </option>
                  </select>
                </td>
                <td style="padding: 0.5rem; border-bottom: 1px solid #eee;">
                  <input v-model="editSpecForm.value" type="text" style="width: 100%; padding: 0.25rem;">
                </td>
                <td style="padding: 0.5rem; border-bottom: 1px solid #eee; color: #666;">
                  {{ specTypes?.find((st) => st.id === editSpecForm.spec_type_id)?.unit || '-' }}
                </td>
                <td style="padding: 0.5rem; border-bottom: 1px solid #eee; text-align: right;">
                  <button type="button" @click="onSaveSpec(spec.id)">Save</button>
                  &nbsp;
                  <button type="button" @click="editingSpecId = null">Cancel</button>
                </td>
              </template>
              <template v-else>
                <td style="padding: 0.5rem; border-bottom: 1px solid #eee;">{{ spec.spec_type?.name || spec.spec_type_id }}</td>
                <td style="padding: 0.5rem; border-bottom: 1px solid #eee;">{{ spec.value }}</td>
                <td style="padding: 0.5rem; border-bottom: 1px solid #eee; color: #666;">{{ spec.spec_type?.unit || '-' }}</td>
                <td style="padding: 0.5rem; border-bottom: 1px solid #eee; text-align: right;">
                  <button type="button" @click="onEditSpec(spec)">Edit</button>
                  &nbsp;
                  <button type="button" @click="onDeleteSpec(spec.id)">Delete</button>
                </td>
              </template>
            </tr>
          </tbody>
        </table>
        <p v-else style="color: #999; margin-bottom: 1rem;">No specifications yet.</p>

        <!-- Add Spec Form -->
        <div style="border: 1px solid #ddd; padding: 1rem;">
          <strong>Add Specification</strong>
          <div style="display: flex; gap: 0.5rem; margin-top: 0.5rem; align-items: flex-end; flex-wrap: wrap;">
            <div>
              <label style="font-size: 0.85rem;">Spec Type</label><br>
              <select v-model="newSpec.spec_type_id" style="padding: 0.25rem;">
                <option :value="null" disabled>-- Select --</option>
                <option v-for="st in specTypes" :key="st.id" :value="st.id">
                  {{ st.name }} ({{ st.data_type }})
                </option>
              </select>
            </div>
            <div>
              <label style="font-size: 0.85rem;">Value</label><br>
              <input v-model="newSpec.value" type="text" placeholder="Value" style="padding: 0.25rem;">
            </div>
            <button type="button" @click="onAddSpec">Add</button>
          </div>
          <p v-if="specError" style="color: red; margin: 0.25rem 0 0; font-size: 0.85rem;">{{ specError }}</p>
        </div>
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
import type { ProductPrice, ProductSpec } from '~/composables/useProducts'

const route = useRoute()
const router = useRouter()
const { getProduct, deleteProduct } = useProducts()
const { getPrices, createPrice, updatePrice, deletePrice } = useProductPrices()
const { getSpecs, createSpec, updateSpec, deleteSpec } = useProductSpecs()
const { getSpecTypes } = useSpecTypes()
const { getMerchantProfile } = useMerchantProfiles()

const id = Number(route.params.id)
const { data: product, error, status } = await getProduct(id)
const { data: prices, refresh: refreshPrices } = await getPrices(id)
const { data: specs, refresh: refreshSpecs } = await getSpecs(id)
const { data: specTypes } = await getSpecTypes()
const { data: merchantProfile } = product.value?.merchant_id
  ? await getMerchantProfile(product.value.merchant_id)
  : { data: ref(null) }

const priceError = ref('')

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
