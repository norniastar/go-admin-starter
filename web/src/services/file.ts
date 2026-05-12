import { request } from './request'
import { createCrudService } from './crud'
import type { PageResult } from '@/types/common'

export interface FileRecord {
  id: number
  fileName: string
  fileKey: string
  fileUrl: string
  fileSize: number
  fileType: string
  storageType: string
}

export const fileService = {
  ...createCrudService<FileRecord>('/api/v1/files', 'file'),
  upload: (file: File) => {
    const data = new FormData()
    data.append('file', file)
    return request<{ file: FileRecord }>({ url: '/api/v1/files/upload', method: 'post', data })
  },
  getList: (data: Record<string, unknown>) =>
    request<PageResult<FileRecord>>({ url: '/api/v1/files/get-list', method: 'post', data }),
  deleteByIds: (ids: number[]) => request<void>({ url: '/api/v1/files/delete-by-ids', method: 'delete', data: { ids } }),
}

