import { request } from './request'
import type { PageResult } from '@/types/common'

export interface OperationRecord {
  id: number
  method: string
  path: string
  status: number
  latency: number
  userId: number
  ip: string
  createdAt: string
}

export interface LoginLogRecord {
  id: number
  username: string
  ip: string
  address: string
  status: number
  message: string
  userAgent: string
  createdAt: string
}

export const operationRecordService = {
  getList: (data: Record<string, unknown>) =>
    request<PageResult<OperationRecord>>({ url: '/api/v1/operation-records/get-list', method: 'post', data }),
  getDetail: (params: { id: number }) =>
    request<{ record: OperationRecord }>({ url: '/api/v1/operation-records/get-detail', method: 'get', params }),
  delete: (params: { id: number }) => request<void>({ url: '/api/v1/operation-records/delete', method: 'delete', params }),
  deleteByIds: (ids: number[]) =>
    request<void>({ url: '/api/v1/operation-records/delete-by-ids', method: 'delete', data: { ids } }),
}

export const loginLogService = {
  getList: (data: Record<string, unknown>) =>
    request<PageResult<LoginLogRecord>>({ url: '/api/v1/login-logs/get-list', method: 'post', data }),
  getDetail: (params: { id: number }) =>
    request<{ log: LoginLogRecord }>({ url: '/api/v1/login-logs/get-detail', method: 'get', params }),
  delete: (params: { id: number }) => request<void>({ url: '/api/v1/login-logs/delete', method: 'delete', params }),
  deleteByIds: (ids: number[]) => request<void>({ url: '/api/v1/login-logs/delete-by-ids', method: 'delete', data: { ids } }),
}

