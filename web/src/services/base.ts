import { request } from './request'
import type { LoginPayload, LoginResult, UserInfoResult } from '@/types/auth'
import type { MenusResult } from '@/types/menu'

export function login(data: LoginPayload) {
  return request<LoginResult>({
    url: '/api/v1/base/login',
    method: 'post',
    data,
  })
}

export function logout() {
  return request<void>({
    url: '/api/v1/base/logout',
    method: 'post',
  })
}

export function getUserInfo() {
  return request<UserInfoResult>({
    url: '/api/v1/base/user-info',
    method: 'get',
  })
}

export function getMenus() {
  return request<MenusResult>({
    url: '/api/v1/base/menus',
    method: 'get',
  })
}
