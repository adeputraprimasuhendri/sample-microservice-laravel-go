import type { TreeNode } from './useCategories'
import type { Product, PaginatedProducts } from './useProducts'

export interface PublicProductParams {
  q?: string
  merchant_id?: number
  category_id?: number
  sort?: 'name' | 'newest' | 'oldest' | 'price_asc' | 'price_desc'
  page?: number
}

export const usePublicCatalog = () => {
  const { catalog } = useApiBase()
  const baseUrl = `${catalog}/public`

  const getProducts = (params: Ref<PublicProductParams> | PublicProductParams) => {
    return useFetch<PaginatedProducts>(`${baseUrl}/products`, { params })
  }

  const getProduct = (id: number) => {
    return useFetch<Product>(`${baseUrl}/products/${id}`)
  }

  const getCategoryTree = (params?: { root_id?: number; max_depth?: number }) => {
    return useFetch<TreeNode[]>(`${baseUrl}/categories/tree`, { params })
  }

  return {
    getProducts,
    getProduct,
    getCategoryTree,
  }
}
