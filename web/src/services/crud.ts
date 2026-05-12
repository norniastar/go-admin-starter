import { request } from './request'
import type { PageQuery, PageResult } from '@/types/common'

export interface IdPayload {
  id: number
}

export interface AuthorityIdPayload {
  authorityId: number
}

export type SavePayload<T> = Partial<T> & { id?: number }

export function createCrudService<T, CreateDto = Partial<T>, UpdateDto = SavePayload<T>>(
  basePath: string,
  detailKey?: string,
) {
  return {
    create: (data: CreateDto) => request<{ id?: number }>({ url: `${basePath}/create`, method: 'post', data }),
    getList: (data: PageQuery & Record<string, unknown>) =>
      request<PageResult<T>>({ url: `${basePath}/get-list`, method: 'post', data }),
    getDetail: (params: IdPayload) =>
      request<Record<string, T>>({ url: `${basePath}/get-detail`, method: 'get', params }).then((result) =>
        detailKey ? result[detailKey] : result,
      ),
    update: (data: UpdateDto) => request<void>({ url: `${basePath}/update`, method: 'put', data }),
    delete: (params: IdPayload) => request<void>({ url: `${basePath}/delete`, method: 'delete', params }),
    deleteByIds: (ids: number[]) => request<void>({ url: `${basePath}/delete-by-ids`, method: 'delete', data: { ids } }),
  }
}
