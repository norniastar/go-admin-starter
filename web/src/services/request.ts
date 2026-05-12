import axios, { AxiosError, type AxiosRequestConfig } from 'axios'
import { useAuthStore } from '@/stores/auth-store'
import type { ApiResponse } from '@/types/common'

const http = axios.create({
  baseURL: import.meta.env.VITE_API_BASE_URL || '',
  timeout: 15000,
})

http.interceptors.request.use((config) => {
  const token = useAuthStore.getState().accessToken
  if (token) {
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})

http.interceptors.response.use(
  (response) => {
    const body = response.data as ApiResponse<unknown>
    if (!body || typeof body.code !== 'number') return response.data

    if (body.code === 0) return body.data

    if (body.code === 40100) {
      useAuthStore.getState().clearAuth()
      if (window.location.pathname !== '/login') window.location.assign('/login')
    }

    return Promise.reject(new Error(body.msg || 'Request failed'))
  },
  (error: AxiosError<ApiResponse<unknown>>) => {
    if (error.response?.status === 401) {
      useAuthStore.getState().clearAuth()
      if (window.location.pathname !== '/login') window.location.assign('/login')
    }
    return Promise.reject(error)
  },
)

export function request<T>(config: AxiosRequestConfig) {
  return http.request<unknown, T>(config)
}

export default http

