import { describe, expect, it } from 'vitest'
import { UnknownComponentPage } from '@/pages/error/unknown-component'
import { createDynamicRoutes, getSidebarMenus, sortMenus } from './dynamic-routes'
import { resolveMenuComponent } from './route-map'
import type { MenuNode } from '@/types/menu'

function menu(overrides: Partial<MenuNode>): MenuNode {
  return {
    id: 1,
    parentId: 0,
    path: '/dashboard',
    name: 'dashboard',
    hidden: false,
    component: 'dashboard/index',
    sort: 1,
    activeName: '',
    meta: {
      title: 'Dashboard',
      icon: 'LayoutDashboard',
      keepAlive: false,
    },
    children: [],
    ...overrides,
  }
}

describe('dynamic routes', () => {
  it('keeps hidden menus in routes but removes them from sidebar', () => {
    const hiddenMenu = menu({ id: 2, path: '/hidden', hidden: true })
    const routes = createDynamicRoutes([hiddenMenu])
    const sidebarMenus = getSidebarMenus([hiddenMenu])

    expect(routes).toHaveLength(1)
    expect(routes[0].path).toBe('/hidden')
    expect(sidebarMenus).toHaveLength(0)
  })

  it('uses fallback component for unknown backend component names', () => {
    expect(resolveMenuComponent('system/missing/index')).toBe(UnknownComponentPage)
  })

  it('sorts menu tree by sort order and id', () => {
    const sorted = sortMenus([
      menu({ id: 3, sort: 3 }),
      menu({ id: 2, sort: 1, children: [menu({ id: 5, sort: 2 }), menu({ id: 4, sort: 1 })] }),
      menu({ id: 1, sort: 1 }),
    ])

    expect(sorted.map((item) => item.id)).toEqual([1, 2, 3])
    expect(sorted[1].children.map((item) => item.id)).toEqual([4, 5])
  })
})

