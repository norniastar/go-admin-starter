import { createElement } from 'react'
import { NavLink } from 'react-router-dom'
import { ScrollArea } from '@/components/ui/scroll-area'
import { Sidebar, SidebarContent, SidebarHeader } from '@/components/ui/sidebar'
import { getIcon } from '@/lib/icons'
import { getSidebarMenus, type SidebarMenuItem } from '@/routes/dynamic-routes'
import { useMenuStore } from '@/stores/menu-store'
import { cn } from '@/lib/utils'

function MenuLink({ item, depth = 0 }: { item: SidebarMenuItem; depth?: number }) {
  const Icon = getIcon(item.meta.icon)

  return (
    <div>
      <NavLink
        to={item.path}
        className={({ isActive }) =>
          cn(
            'flex h-9 items-center gap-2 rounded-md px-3 text-sm text-slate-600 transition-colors hover:bg-slate-100 hover:text-slate-950',
            isActive && 'bg-slate-950 text-white hover:bg-slate-950 hover:text-white',
          )
        }
        style={{ paddingLeft: 12 + depth * 14 }}
      >
        {createElement(Icon, { className: 'h-4 w-4 shrink-0' })}
        <span className="truncate">{item.meta.title}</span>
      </NavLink>
      {item.children.length > 0 && (
        <div className="mt-1 space-y-1">
          {item.children.map((child) => (
            <MenuLink key={child.id} item={child} depth={depth + 1} />
          ))}
        </div>
      )}
    </div>
  )
}

export function AppSidebar() {
  const menus = useMenuStore((state) => state.menus)
  const sidebarMenus = getSidebarMenus(menus)

  return (
    <Sidebar className="hidden lg:flex">
      <SidebarHeader>
        <div className="text-base font-semibold tracking-normal text-slate-950">Go Admin</div>
        <div className="text-xs text-slate-500">Starter Console</div>
      </SidebarHeader>
      <SidebarContent>
        <ScrollArea className="h-full">
          <nav className="space-y-1">
            {sidebarMenus.map((item) => (
              <MenuLink key={item.id} item={item} />
            ))}
          </nav>
        </ScrollArea>
      </SidebarContent>
    </Sidebar>
  )
}
