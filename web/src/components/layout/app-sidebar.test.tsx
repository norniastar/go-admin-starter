import { render, screen } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { beforeEach, describe, expect, it } from 'vitest'
import { AppSidebar } from './app-sidebar'
import { useMenuStore } from '@/stores/menu-store'

describe('app sidebar', () => {
  beforeEach(() => {
    useMenuStore.getState().clearMenus()
  })

  it('renders backend menus from menu store', () => {
    useMenuStore.getState().setMenus([
      {
        id: 1,
        parentId: 0,
        path: '/dashboard',
        name: 'dashboard',
        hidden: false,
        component: 'dashboard/index',
        sort: 1,
        activeName: '',
        meta: { title: 'Dashboard', icon: 'LayoutDashboard', keepAlive: false },
        children: [],
      },
    ])

    render(
      <MemoryRouter>
        <AppSidebar />
      </MemoryRouter>,
    )

    expect(screen.getByText('Dashboard')).toBeInTheDocument()
  })
})

