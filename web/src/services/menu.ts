import { request } from './request'
import { createCrudService } from './crud'
import type { MenuNode } from '@/types/menu'

export const menuService = {
  ...createCrudService<MenuNode>('/api/v1/menus', 'menu'),
  getList: (data: Record<string, unknown>) =>
    request<{ list: MenuNode[] }>({ url: '/api/v1/menus/get-list', method: 'post', data }),
  getTree: (data: Record<string, unknown> = {}) =>
    request<{ tree: MenuNode[] }>({ url: '/api/v1/menus/get-tree', method: 'post', data }),
  getAuthorityMenus: (data: { authorityId: number }) =>
    request<{ menuIds: number[] }>({ url: '/api/v1/menus/get-authority-menus', method: 'post', data }),
  setAuthorityMenus: (data: { authorityId: number; menuIds: number[] }) =>
    request<void>({ url: '/api/v1/menus/set-authority-menus', method: 'post', data }),
}

