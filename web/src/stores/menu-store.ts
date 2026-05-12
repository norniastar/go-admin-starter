import { create } from 'zustand'
import { persist } from 'zustand/middleware'
import type { MenuNode } from '@/types/menu'

interface MenuState {
  menus: MenuNode[]
  setMenus: (menus: MenuNode[]) => void
  clearMenus: () => void
}

export const useMenuStore = create<MenuState>()(
  persist(
    (set) => ({
      menus: [],
      setMenus: (menus) => set({ menus }),
      clearMenus: () => set({ menus: [] }),
    }),
    {
      name: 'go-admin-menus',
      partialize: (state) => ({ menus: state.menus }),
    },
  ),
)
