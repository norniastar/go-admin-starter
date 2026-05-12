import { render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MemoryRouter } from 'react-router-dom'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import LoginPage, { loginSchema } from './index'
import { useAuthStore } from '@/stores/auth-store'
import { useMenuStore } from '@/stores/menu-store'

vi.mock('@/services/base', () => ({
  login: vi.fn(async () => ({ accessToken: 'token-1' })),
  getUserInfo: vi.fn(async () => ({
    user: {
      id: 1,
      uuid: 'u1',
      username: 'admin',
      nickName: 'Admin',
      headerImg: '',
      authorityId: 888,
      phone: '',
      email: '',
      enable: 1,
    },
    authorities: [{ authorityId: 888, authorityName: 'admin', parentId: 0, defaultRouter: 'dashboard' }],
    preferences: { themeMode: 'light', sidebarMode: 'expanded', layoutMode: 'side' },
  })),
  getMenus: vi.fn(async () => ({
    menus: [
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
    ],
  })),
}))

vi.mock('react-router-dom', async () => {
  const actual = await vi.importActual<typeof import('react-router-dom')>('react-router-dom')
  return {
    ...actual,
    useNavigate: () => vi.fn(),
  }
})

describe('login page', () => {
  beforeEach(() => {
    useAuthStore.getState().clearAuth()
    useMenuStore.getState().clearMenus()
  })

  it('validates required username and password', () => {
    const result = loginSchema.safeParse({ username: '', password: '' })

    expect(result.success).toBe(false)
  })

  it('stores token, user info, and menus after successful login', async () => {
    render(
      <MemoryRouter>
        <LoginPage />
      </MemoryRouter>,
    )

    await userEvent.click(screen.getByRole('button', { name: /登录/ }))

    await waitFor(() => {
      expect(useAuthStore.getState().accessToken).toBe('token-1')
      expect(useAuthStore.getState().user?.username).toBe('admin')
      expect(useMenuStore.getState().menus).toHaveLength(1)
    })
  })
})

