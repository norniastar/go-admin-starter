import { render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MemoryRouter } from 'react-router-dom'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { UserMenu } from './user-menu'
import { useAuthStore } from '@/stores/auth-store'
import { useMenuStore } from '@/stores/menu-store'

vi.mock('@/services/base', () => ({
  logout: vi.fn(async () => undefined),
}))

describe('user menu', () => {
  beforeEach(() => {
    useAuthStore.getState().setToken('token-1')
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
  })

  it('clears token and menus on logout', async () => {
    render(
      <MemoryRouter>
        <UserMenu />
      </MemoryRouter>,
    )

    await userEvent.click(screen.getByRole('button', { name: '退出登录' }))

    await waitFor(() => {
      expect(useAuthStore.getState().accessToken).toBe('')
      expect(useMenuStore.getState().menus).toHaveLength(0)
    })
  })
})

