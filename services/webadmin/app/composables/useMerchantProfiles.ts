export interface MerchantProfile {
  id: number
  store_name: string
  description: string | null
  phone: string | null
  address: string | null
  city: string | null
  province: string | null
  postal_code: string | null
  created_at: string
  updated_at: string
}

export interface PaginatedMerchantProfiles {
  data: MerchantProfile[]
  current_page: number
  last_page: number
  per_page: number
  total: number
  from: number | null
  to: number | null
}

export interface MerchantProfileIndexParams {
  q?: string
  city?: string
  sort?: 'store_name' | 'newest' | 'oldest'
  page?: number
}

export interface StoreMerchantProfilePayload {
  store_name: string
  description?: string | null
  phone?: string | null
  address?: string | null
  city?: string | null
  province?: string | null
  postal_code?: string | null
}

export interface UpdateMerchantProfilePayload {
  store_name?: string
  description?: string | null
  phone?: string | null
  address?: string | null
  city?: string | null
  province?: string | null
  postal_code?: string | null
}

export const useMerchantProfiles = () => {
  const { merchant } = useApiBase()
  const baseUrl = `${merchant}/merchants`

  const getMerchantProfiles = (params?: Ref<MerchantProfileIndexParams> | MerchantProfileIndexParams) => {
    return useFetch<PaginatedMerchantProfiles>(baseUrl, {
      params,
      headers: computed(() => {
        const { token } = useAuthState()
        return token.value ? { Authorization: `Bearer ${token.value}` } : {}
      }),
    })
  }

  const getMerchantProfile = (id: number) => {
    return useFetch<MerchantProfile>(`${baseUrl}/${id}`, {
      headers: computed(() => {
        const { token } = useAuthState()
        return token.value ? { Authorization: `Bearer ${token.value}` } : {}
      }),
    })
  }

  const createMerchantProfile = (payload: StoreMerchantProfilePayload) => {
    const { token } = useAuthState()
    return $fetch<MerchantProfile>(baseUrl, {
      method: 'POST',
      body: payload,
      headers: token.value ? { Authorization: `Bearer ${token.value}` } : {},
    })
  }

  const updateMerchantProfile = (id: number, payload: UpdateMerchantProfilePayload) => {
    const { token } = useAuthState()
    return $fetch<MerchantProfile>(`${baseUrl}/${id}`, {
      method: 'PATCH',
      body: payload,
      headers: token.value ? { Authorization: `Bearer ${token.value}` } : {},
    })
  }

  const deleteMerchantProfile = (id: number) => {
    const { token } = useAuthState()
    return $fetch<void>(`${baseUrl}/${id}`, {
      method: 'DELETE',
      headers: token.value ? { Authorization: `Bearer ${token.value}` } : {},
    })
  }

  return {
    getMerchantProfiles,
    getMerchantProfile,
    createMerchantProfile,
    updateMerchantProfile,
    deleteMerchantProfile,
  }
}
