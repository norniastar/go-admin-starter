import { Moon, PanelLeft, Sun } from 'lucide-react'
import { useMatches } from 'react-router-dom'
import { Button } from '@/components/ui/button'
import { Separator } from '@/components/ui/separator'
import { preferenceService } from '@/services/preference'
import { UserMenu } from './user-menu'
import { usePreferenceStore } from '@/stores/preference-store'

export function Topbar() {
  const matches = useMatches()
  const title = [...matches].reverse().find((match) => typeof match.handle === 'object' && match.handle)?.handle as
    | { title?: string }
    | undefined
  const preference = usePreferenceStore((state) => state.preference)
  const setPreference = usePreferenceStore((state) => state.setPreference)

  async function updatePreference(next: Partial<typeof preference>) {
    const merged = { ...preference, ...next }
    setPreference(merged)
    try {
      const result = await preferenceService.updateCurrent(merged)
      setPreference(result.preferences)
    } catch {
      setPreference(preference)
    }
  }

  return (
    <header className="flex h-14 shrink-0 items-center justify-between border-b border-slate-200 bg-white px-4">
      <div className="flex items-center gap-3">
        <Button
          variant="ghost"
          size="icon"
          aria-label="切换侧边栏"
          onClick={() => void updatePreference({ sidebarMode: preference.sidebarMode === 'collapsed' ? 'expanded' : 'collapsed' })}
        >
          <PanelLeft className="h-4 w-4" />
        </Button>
        <Separator className="h-5 w-px" />
        <div className="text-sm font-medium text-slate-700">{title?.title || '控制台'}</div>
      </div>
      <div className="flex items-center gap-2">
        <Button
          variant="ghost"
          size="icon"
          aria-label="切换主题"
          onClick={() => void updatePreference({ themeMode: preference.themeMode === 'dark' ? 'light' : 'dark' })}
        >
          {preference.themeMode === 'dark' ? <Sun className="h-4 w-4" /> : <Moon className="h-4 w-4" />}
        </Button>
        <UserMenu />
      </div>
    </header>
  )
}
