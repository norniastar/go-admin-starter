import { useEffect } from 'react'
import { Outlet } from 'react-router-dom'
import { preferenceService } from '@/services/preference'
import { usePreferenceStore } from '@/stores/preference-store'
import { AppSidebar } from './app-sidebar'
import { Topbar } from './topbar'

export function AppShell() {
  const setPreference = usePreferenceStore((state) => state.setPreference)

  useEffect(() => {
    preferenceService
      .getCurrent()
      .then((result) => setPreference(result.preferences))
      .catch(() => undefined)
  }, [setPreference])

  return (
    <div className="flex min-h-screen bg-slate-50 text-slate-950">
      <AppSidebar />
      <div className="flex min-w-0 flex-1 flex-col">
        <Topbar />
        <main className="min-w-0 flex-1 p-4 lg:p-6">
          <Outlet />
        </main>
      </div>
    </div>
  )
}
