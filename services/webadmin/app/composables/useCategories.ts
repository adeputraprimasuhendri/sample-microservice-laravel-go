import {useApiBase} from "~/composables/useApiBase.ts";

export interface Category {
  id: number
  name: string
  slug: string
  parent_id: number | null
  sort_order: number
  created_at: string
  updated_at: string
  children?: Category[]
}

export interface TreeNode {
  id: number
  name: string
  slug: string
  parent_id: number | null
  sort_order: number
  children: TreeNode[]
}

export interface StoreCategoryPayload {
  name: string
  slug: string
  parent_id?: number | null
  sort_order?: number | null
}

export interface UpdateCategoryPayload {
  name?: string
  slug?: string
  parent_id?: number | null
  sort_order?: number
}

export interface TreeParams {
  root_id?: number
  max_depth?: number
}

export const useCategories = () => {
  const { catalog } = useApiBase()
  const baseUrl = `${catalog}/categories`

  const getTree = (params?: TreeParams) => {
    return useFetch<TreeNode[]>(baseUrl + '/tree/tree', {
      params,
      headers: computed(() => {
        const { token } = useAuthState()
        return token.value ? { Authorization: `Bearer ${token.value}` } : {}
      }),
    })
  }

  const getCategory = (id: number) => {
    return useFetch<Category>(`${baseUrl}/${id}`, {
      headers: computed(() => {
        const { token } = useAuthState()
        return token.value ? { Authorization: `Bearer ${token.value}` } : {}
      }),
    })
  }

  const getAncestors = (id: number) => {
    return useFetch<Category[]>(`${baseUrl}/${id}/ancestors`, {
      headers: computed(() => {
        const { token } = useAuthState()
        return token.value ? { Authorization: `Bearer ${token.value}` } : {}
      }),
    })
  }

  const createCategory = (payload: StoreCategoryPayload) => {
    const { token } = useAuthState()
    return $fetch<Category>(baseUrl, {
      method: 'POST',
      body: payload,
      headers: token.value ? { Authorization: `Bearer ${token.value}` } : {},
    })
  }

  const updateCategory = (id: number, payload: UpdateCategoryPayload) => {
    const { token } = useAuthState()
    return $fetch<Category>(`${baseUrl}/${id}`, {
      method: 'PATCH',
      body: payload,
      headers: token.value ? { Authorization: `Bearer ${token.value}` } : {},
    })
  }

  const deleteCategory = (id: number) => {
    const { token } = useAuthState()
    return $fetch<void>(`${baseUrl}/${id}`, {
      method: 'DELETE',
      headers: token.value ? { Authorization: `Bearer ${token.value}` } : {},
    })
  }

  return {
    getTree,
    getCategory,
    getAncestors,
    createCategory,
    updateCategory,
    deleteCategory,
  }
}
