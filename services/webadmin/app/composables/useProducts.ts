import type { Category } from './useCategories'

export interface ProductPrice {
  id: number
  product_id: number
  price_type: string
  amount: string
  currency: string
  created_at: string
  updated_at: string
}

export interface SpecType {
  id: number
  name: string
  data_type: 'text' | 'number' | 'boolean'
  unit: string | null
  created_at: string
  updated_at: string
}

export interface ProductSpec {
  id: number
  product_id: number
  spec_type_id: number
  value: string
  created_at: string
  updated_at: string
  spec_type?: SpecType
}

export interface Product {
  id: number
  merchant_id: number
  category_id: number
  name: string
  slug: string
  description: string | null
  sku: string
  stock_quantity: number
  is_active: boolean
  created_at: string
  updated_at: string
  category?: Category
  prices?: ProductPrice[]
  specs?: ProductSpec[]
}

export interface PaginatedProducts {
  data: Product[]
  current_page: number
  last_page: number
  per_page: number
  total: number
  from: number | null
  to: number | null
}

export interface ProductIndexParams {
  q?: string
  merchant_id?: number
  category_id?: number
  is_active?: boolean
  sort?: 'name' | 'newest' | 'oldest'
  page?: number
}

export interface StoreProductPayload {
  merchant_id: number
  category_id: number
  name: string
  slug: string
  description?: string | null
  sku: string
  stock_quantity?: number | null
  is_active?: boolean | null
}

export interface UpdateProductPayload {
  merchant_id?: number
  category_id?: number
  name?: string
  slug?: string
  description?: string | null
  sku?: string
  stock_quantity?: number
  is_active?: boolean
}

export interface StorePricePayload {
  price_type: string
  amount: string
  currency?: string
}

export interface UpdatePricePayload {
  price_type?: string
  amount?: string
  currency?: string
}

export interface StoreSpecTypePayload {
  name: string
  data_type: 'text' | 'number' | 'boolean'
  unit?: string | null
}

export interface UpdateSpecTypePayload {
  name?: string
  data_type?: 'text' | 'number' | 'boolean'
  unit?: string | null
}

export interface StoreSpecPayload {
  spec_type_id: number
  value: string
}

export interface UpdateSpecPayload {
  spec_type_id?: number
  value?: string
}

export const useProducts = () => {
  const { catalog } = useApiBase()
  const baseUrl = `${catalog}/products`

  const getProducts = (params: Ref<ProductIndexParams> | ProductIndexParams) => {
    return useFetch<PaginatedProducts>(baseUrl, {
      params,
      headers: computed(() => {
        const { token } = useAuthState()
        return token.value ? { Authorization: `Bearer ${token.value}` } : {}
      }),
    })
  }

  const getProduct = (id: number) => {
    return useFetch<Product>(`${baseUrl}/${id}`, {
      headers: computed(() => {
        const { token } = useAuthState()
        return token.value ? { Authorization: `Bearer ${token.value}` } : {}
      }),
    })
  }

  const createProduct = (payload: StoreProductPayload) => {
    const { token } = useAuthState()
    return $fetch<Product>(baseUrl, {
      method: 'POST',
      body: payload,
      headers: token.value ? { Authorization: `Bearer ${token.value}` } : {},
    })
  }

  const updateProduct = (id: number, payload: UpdateProductPayload) => {
    const { token } = useAuthState()
    return $fetch<Product>(`${baseUrl}/${id}`, {
      method: 'PATCH',
      body: payload,
      headers: token.value ? { Authorization: `Bearer ${token.value}` } : {},
    })
  }

  const deleteProduct = (id: number) => {
    const { token } = useAuthState()
    return $fetch<void>(`${baseUrl}/${id}`, {
      method: 'DELETE',
      headers: token.value ? { Authorization: `Bearer ${token.value}` } : {},
    })
  }

  return {
    getProducts,
    getProduct,
    createProduct,
    updateProduct,
    deleteProduct,
  }
}

export const useProductPrices = () => {
  const { catalog } = useApiBase()
  const baseUrl = (productId: number) =>
    `${catalog}/products/${productId}/prices`

  const getPrices = (productId: number) => {
    return useFetch<ProductPrice[]>(baseUrl(productId), {
      headers: computed(() => {
        const { token } = useAuthState()
        return token.value ? { Authorization: `Bearer ${token.value}` } : {}
      }),
    })
  }

  const createPrice = (productId: number, payload: StorePricePayload) => {
    const { token } = useAuthState()
    return $fetch<ProductPrice>(baseUrl(productId), {
      method: 'POST',
      body: payload,
      headers: token.value ? { Authorization: `Bearer ${token.value}` } : {},
    })
  }

  const updatePrice = (productId: number, priceId: number, payload: UpdatePricePayload) => {
    const { token } = useAuthState()
    return $fetch<ProductPrice>(`${baseUrl(productId)}/${priceId}`, {
      method: 'PATCH',
      body: payload,
      headers: token.value ? { Authorization: `Bearer ${token.value}` } : {},
    })
  }

  const deletePrice = (productId: number, priceId: number) => {
    const { token } = useAuthState()
    return $fetch<void>(`${baseUrl(productId)}/${priceId}`, {
      method: 'DELETE',
      headers: token.value ? { Authorization: `Bearer ${token.value}` } : {},
    })
  }

  return {
    getPrices,
    createPrice,
    updatePrice,
    deletePrice,
  }
}

export const useSpecTypes = () => {
  const { catalog } = useApiBase()
  const baseUrl = `${catalog}/spec-types`

  const getSpecTypes = () => {
    return useFetch<SpecType[]>(baseUrl, {
      headers: computed(() => {
        const { token } = useAuthState()
        return token.value ? { Authorization: `Bearer ${token.value}` } : {}
      }),
    })
  }

  const createSpecType = (payload: StoreSpecTypePayload) => {
    const { token } = useAuthState()
    return $fetch<SpecType>(baseUrl, {
      method: 'POST',
      body: payload,
      headers: token.value ? { Authorization: `Bearer ${token.value}` } : {},
    })
  }

  const updateSpecType = (id: number, payload: UpdateSpecTypePayload) => {
    const { token } = useAuthState()
    return $fetch<SpecType>(`${baseUrl}/${id}`, {
      method: 'PATCH',
      body: payload,
      headers: token.value ? { Authorization: `Bearer ${token.value}` } : {},
    })
  }

  const deleteSpecType = (id: number) => {
    const { token } = useAuthState()
    return $fetch<void>(`${baseUrl}/${id}`, {
      method: 'DELETE',
      headers: token.value ? { Authorization: `Bearer ${token.value}` } : {},
    })
  }

  return {
    getSpecTypes,
    createSpecType,
    updateSpecType,
    deleteSpecType,
  }
}

export const useProductSpecs = () => {
  const { catalog } = useApiBase()
  const baseUrl = (productId: number) =>
    `${catalog}/products/${productId}/specs`

  const getSpecs = (productId: number) => {
    return useFetch<ProductSpec[]>(baseUrl(productId), {
      headers: computed(() => {
        const { token } = useAuthState()
        return token.value ? { Authorization: `Bearer ${token.value}` } : {}
      }),
    })
  }

  const createSpec = (productId: number, payload: StoreSpecPayload) => {
    const { token } = useAuthState()
    return $fetch<ProductSpec>(baseUrl(productId), {
      method: 'POST',
      body: payload,
      headers: token.value ? { Authorization: `Bearer ${token.value}` } : {},
    })
  }

  const updateSpec = (productId: number, specId: number, payload: UpdateSpecPayload) => {
    const { token } = useAuthState()
    return $fetch<ProductSpec>(`${baseUrl(productId)}/${specId}`, {
      method: 'PATCH',
      body: payload,
      headers: token.value ? { Authorization: `Bearer ${token.value}` } : {},
    })
  }

  const deleteSpec = (productId: number, specId: number) => {
    const { token } = useAuthState()
    return $fetch<void>(`${baseUrl(productId)}/${specId}`, {
      method: 'DELETE',
      headers: token.value ? { Authorization: `Bearer ${token.value}` } : {},
    })
  }

  return {
    getSpecs,
    createSpec,
    updateSpec,
    deleteSpec,
  }
}
