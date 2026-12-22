import type { AuthUser } from './useAuth'

export function useAuthState() {
  const token = useCookie<string | null>('auth_token', { default: () => null })
  const user = useState<AuthUser | null>('auth_user', () => null)

  const isLoggedIn = computed(() => !!token.value)

  function setAuth(newToken: string, newUser: AuthUser) {
    token.value = newToken
    user.value = newUser
  }

  function clearAuth() {
    token.value = null
    user.value = null
  }

  return {
    token,
    user,
    isLoggedIn,
    setAuth,
    clearAuth,
  }
}
