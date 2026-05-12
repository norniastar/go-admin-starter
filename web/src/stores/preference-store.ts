import { create } from 'zustand'
import { persist } from 'zustand/middleware'
import type { UserPreference } from '@/types/auth'

const defaultPreference: UserPreference = {
  themeMode: 'light',
  sidebarMode: 'expanded',
  layoutMode: 'side',
}

function applyPreference(preference: UserPreference) {
  if (typeof document === 'undefined') return

  const root = document.documentElement
  root.dataset.theme = preference.themeMode
  root.dataset.sidebar = preference.sidebarMode
  root.dataset.layout = preference.layoutMode
  root.classList.toggle('dark', preference.themeMode === 'dark')
}

interface PreferenceState {
  preference: UserPreference
  setPreference: (preference: Partial<UserPreference>) => void
}

export const usePreferenceStore = create<PreferenceState>()(
  persist(
    (set, get) => ({
      preference: defaultPreference,
      setPreference: (preference) => {
        const next = { ...get().preference, ...preference }
        applyPreference(next)
        set({ preference: next })
      },
    }),
    {
      name: 'go-admin-preference',
      onRehydrateStorage: () => (state) => {
        if (state) applyPreference(state.preference)
      },
    },
  ),
)

