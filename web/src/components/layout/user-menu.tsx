import { LogOut } from 'lucide-react'
import { useNavigate } from 'react-router-dom'
import { Button } from '@/components/ui/button'
import { logout } from '@/services/base'
import { useAuthStore } from '@/stores/auth-store'
import { useMenuStore } from '@/stores/menu-store'

export function UserMenu() {
  const navigate = useNavigate()
  const user = useAuthStore((state) => state.user)
  const clearAuth = useAuthStore((state) => state.clearAuth)
  const clearMenus = useMenuStore((state) => state.clearMenus)

  async function handleLogout() {
    try {
      await logout()
    } finally {
      clearAuth()
      clearMenus()
      navigate('/login', { replace: true })
    }
  }

  return (
    <div className="flex items-center gap-3">
      <div className="hidden text-right sm:block">
        <div className="text-sm font-medium text-slate-900">{user?.nickName || user?.username || 'Admin'}</div>
        <div className="text-xs text-slate-500">{user?.email || 'System user'}</div>
      </div>
      <Button variant="ghost" size="icon" onClick={handleLogout} aria-label="退出登录">
        <LogOut className="h-4 w-4" />
      </Button>
    </div>
  )
}

