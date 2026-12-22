import {useApiBase} from "~/composables/useApiBase.ts";

export interface AuthUser {
  id: number
  name: string
  email: string
  email_verified_at: string | null
  created_at: string
  updated_at: string
}

export interface AuthResponse {
  token: string
  type: string
  user: AuthUser
}

export interface RegisterPayload {
  name: string
  email: string
  password: string
  password_confirmation: string
}

export interface LoginPayload {
  email: string
  password: string
}

export function useAuth() {
  const { auth } = useApiBase()
  const baseUrl = auth

  function register(payload: RegisterPayload) {
    return $fetch<AuthResponse>(`${baseUrl}/register`, {
      method: 'POST',
      body: payload,
    })
  }

  function login(payload: LoginPayload) {
    return $fetch<AuthResponse>(`${baseUrl}/login`, {
      method: 'POST',
      body: payload,
    })
  }

  function getProfile(token: string) {
    return $fetch<AuthUser>(`${baseUrl}/profile`, {
      headers: {
        Authorization: `Bearer ${token}`,
      },
    })
  }

  return {
    register,
    login,
    getProfile,
  }
}
