import { createElement, type ReactNode } from 'react'
import type { RouteObject } from 'react-router-dom'
import { resolveMenuComponent } from './route-map'
import type { MenuNode } from '@/types/menu'

export interface SidebarMenuItem extends MenuNode {
  children: SidebarMenuItem[]
}

function normalizePath(path: string) {
  if (!path) return '/'
  return path.startsWith('/') ? path : `/${path}`
}

export function sortMenus(menus: MenuNode[]): MenuNode[] {
  return [...menus]
    .sort((a, b) => a.sort - b.sort || a.id - b.id)
    .map((menu) => ({ ...menu, children: sortMenus(menu.children ?? []) }))
}

export function getSidebarMenus(menus: MenuNode[]): SidebarMenuItem[] {
  return sortMenus(menus)
    .filter((menu) => !menu.hidden)
    .map((menu) => ({
      ...menu,
      children: getSidebarMenus(menu.children ?? []),
    }))
}

export function createDynamicRoutes(menus: MenuNode[]): RouteObject[] {
  return sortMenus(menus).flatMap((menu) => {
    const Component = resolveMenuComponent(menu.component)
    const route: RouteObject = {
      path: normalizePath(menu.path),
      element: createElement(Component) as ReactNode,
      handle: {
        menu,
        title: menu.meta.title,
        keepAlive: menu.meta.keepAlive,
      },
    }

    return [route, ...createDynamicRoutes(menu.children ?? [])]
  })
}
