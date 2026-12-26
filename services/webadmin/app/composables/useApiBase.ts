export function useApiBase() {
  const config = useRuntimeConfig()
  // Server-side (SSR): use internal Docker network URL (kong:8000)
  // Client-side (browser): use public host URL (127.0.0.1:8000)
  const baseUrl = import.meta.server
    ? config.apiBaseUrl
    : config.public.apiBaseUrl

  return {
    catalog: `${baseUrl}/catalog`,
    merchant: `${baseUrl}/merchant`,
    auth: `${baseUrl}/auth`,
    media: `${baseUrl}/media`,
  }
}
