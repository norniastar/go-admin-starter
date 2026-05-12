import { request } from './request'
import { createCrudService } from './crud'
import type { PageResult } from '@/types/common'
import type { Authority } from '@/types/auth'

export const authorityService = {
  ...createCrudService<Authority, Partial<Authority>, Partial<Authority>>('/api/v1/authorities', 'authority'),
  getList: (data: Record<string, unknown>) =>
    request<PageResult<Authority>>({ url: '/api/v1/authorities/get-list', method: 'post', data }),
  getDetail: (params: { authorityId: number }) =>
    request<{ authority: Authority }>({ url: '/api/v1/authorities/get-detail', method: 'get', params }).then(
      (result) => result.authority,
    ),
  delete: (params: { authorityId: number }) =>
    request<void>({ url: '/api/v1/authorities/delete', method: 'delete', params }),
  copy: (data: { sourceAuthorityId: number; authorityId: number; authorityName: string }) =>
    request<void>({ url: '/api/v1/authorities/copy', method: 'post', data }),
}

