import { create } from 'zustand'
import { persist } from 'zustand/middleware'
import type { Authority, CurrentUser } from '@/types/auth'

interface AuthState {
  accessToken: string
  user: CurrentUser | null
  authorities: Authority[]
  authorityId: number | null
  setToken: (accessToken: string) => void
  setUserInfo: (user: CurrentUser, authorities: Authority[]) => void
  setAuthorityId: (authorityId: number) => void
  clearAuth: () => void
}

export const useAuthStore = create<AuthState>()(
  persist(
    (set) => ({
      accessToken: '',
      user: null,
      authorities: [],
      authorityId: null,
      setToken: (accessToken) => set({ accessToken }),
      setUserInfo: (user, authorities) => set({ user, authorities, authorityId: user.authorityId }),
      setAuthorityId: (authorityId) => set({ authorityId }),
      clearAuth: () => set({ accessToken: '', user: null, authorities: [], authorityId: null }),
    }),
    {
      name: 'go-admin-auth',
      partialize: (state) => ({
        accessToken: state.accessToken,
        user: state.user,
        authorities: state.authorities,
        authorityId: state.authorityId,
      }),
    },
  ),
)

