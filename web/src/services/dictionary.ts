import { request } from './request'
import { createCrudService } from './crud'
import type { PageResult } from '@/types/common'

export interface DictionaryRecord {
  id: number
  name: string
  type: string
  status: number
  description: string
}

export interface DictionaryDetailRecord {
  id: number
  dictionaryId: number
  label: string
  value: string
  status: number
  sort: number
}

export const dictionaryService = {
  ...createCrudService<DictionaryRecord>('/api/v1/dictionaries', 'dictionary'),
  getList: (data: Record<string, unknown>) =>
    request<PageResult<DictionaryRecord>>({ url: '/api/v1/dictionaries/get-list', method: 'post', data }),
}

export const dictionaryDetailService = {
  ...createCrudService<DictionaryDetailRecord>('/api/v1/dictionary-details', 'detail'),
  getList: (data: Record<string, unknown>) =>
    request<PageResult<DictionaryDetailRecord>>({ url: '/api/v1/dictionary-details/get-list', method: 'post', data }),
  getByType: (params: { type: string }) =>
    request<{ list: DictionaryDetailRecord[] }>({ url: '/api/v1/dictionary-details/get-by-type', method: 'get', params }),
}

