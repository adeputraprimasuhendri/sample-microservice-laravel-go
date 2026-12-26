export interface MediaFile {
  id: number
  disk: string
  bucket: string
  path: string
  filename: string
  original_name: string
  mime_type: string
  size: number
  entity_type: string | null
  entity_id: number | null
  sort_order: number
  created_at: string
  updated_at: string
}

export interface MediaFileUrl {
  url: string
  expires_in: string
}

export interface MediaIndexParams {
  entity_type?: string
  entity_id?: number
  mime_type?: string
  sort?: 'newest' | 'oldest' | 'name' | 'size' | 'sort_order'
  page?: number
}

export const useMedia = () => {
  const { media } = useApiBase()
  const baseUrl = `${media}/files`
  const publicUrl = `${media}/public/files`

  const getFiles = (params: Ref<MediaIndexParams> | MediaIndexParams) => {
    return useFetch<{ data: MediaFile[]; current_page: number; last_page: number }>(baseUrl, {
      params,
      headers: computed(() => {
        const { token } = useAuthState()
        return token.value ? { Authorization: `Bearer ${token.value}` } : {}
      }),
    })
  }

  const getPublicFiles = (params: Ref<MediaIndexParams> | MediaIndexParams) => {
    return useFetch<{ data: MediaFile[]; current_page: number; last_page: number }>(`${publicUrl}`, {
      params,
    })
  }

  const getFileUrl = (id: number) => {
    return { url: `${publicUrl}/${id}/content` }
  }

  const uploadFile = (file: File, options?: { entity_type?: string; entity_id?: number; sort_order?: number }) => {
    const { token } = useAuthState()
    const formData = new FormData()
    formData.append('file', file)
    if (options?.entity_type) formData.append('entity_type', options.entity_type)
    if (options?.entity_id) formData.append('entity_id', String(options.entity_id))
    if (options?.sort_order !== undefined) formData.append('sort_order', String(options.sort_order))

    return $fetch<MediaFile>(baseUrl, {
      method: 'POST',
      body: formData,
      headers: token.value ? { Authorization: `Bearer ${token.value}` } : {},
    })
  }

  const deleteFile = (id: number) => {
    const { token } = useAuthState()
    return $fetch<void>(`${baseUrl}/${id}`, {
      method: 'DELETE',
      headers: token.value ? { Authorization: `Bearer ${token.value}` } : {},
    })
  }

  const getPublicContentUrl = (fileId: number) => {
    return `${publicUrl}/${fileId}/content`
  }

  return {
    getFiles,
    getPublicFiles,
    getFileUrl,
    getPublicContentUrl,
    uploadFile,
    deleteFile,
  }
}
