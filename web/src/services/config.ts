import { request } from './request'
import { createCrudService } from './crud'
import type { PageResult } from '@/types/common'

export interface ConfigRecord {
  id: number
  configKey: string
  configValue: string
  configType: string
  description: string
}

export const configService = {
  ...createCrudService<ConfigRecord>('/api/v1/configs', 'config'),
  getList: (data: Record<string, unknown>) =>
    request<PageResult<ConfigRecord>>({ url: '/api/v1/configs/get-list', method: 'post', data }),
  getByKey: (params: { configKey: string }) =>
    request<{ config: ConfigRecord }>({ url: '/api/v1/configs/get-by-key', method: 'get', params }),
}

