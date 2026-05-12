import { request } from './request'
import { createCrudService } from './crud'
import type { PageResult } from '@/types/common'

export interface UserRecord {
  id: number
  username: string
  nickName: string
  headerImg: string
  authorityId: number
  authorityName?: string
  phone: string
  email: string
  enable: number
}

export const userService = {
  ...createCrudService<UserRecord>('/api/v1/users', 'user'),
  getList: (data: Record<string, unknown>) => request<PageResult<UserRecord>>({ url: '/api/v1/users/get-list', method: 'post', data }),
  setAuthorities: (data: { id: number; authorityId: number; authorityIds: number[] }) =>
    request<void>({ url: '/api/v1/users/set-authorities', method: 'post', data }),
  changePassword: (data: { id: number; password: string }) =>
    request<void>({ url: '/api/v1/users/change-password', method: 'post', data }),
  updateStatus: (data: { id: number; enable: number }) =>
    request<void>({ url: '/api/v1/users/update-status', method: 'put', data }),
}

