import { request } from './request'
import { createCrudService } from './crud'
import type { PageResult } from '@/types/common'

export interface ApiRecord {
  id: number
  path: string
  description: string
  apiGroup: string
  method: string
}

export const apiService = {
  ...createCrudService<ApiRecord>('/api/v1/apis', 'api'),
  getList: (data: Record<string, unknown>) =>
    request<PageResult<ApiRecord>>({ url: '/api/v1/apis/get-list', method: 'post', data }),
  getAll: () => request<{ list: ApiRecord[] }>({ url: '/api/v1/apis/get-all', method: 'get' }),
  deleteByIds: (ids: number[]) => request<void>({ url: '/api/v1/apis/delete-by-ids', method: 'delete', data: { ids } }),
}

