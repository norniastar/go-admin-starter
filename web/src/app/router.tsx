import { Suspense, useMemo } from 'react'
import { createBrowserRouter, RouterProvider } from 'react-router-dom'
import { createDynamicRoutes } from '@/routes/dynamic-routes'
import { createStaticRoutes } from '@/routes/static-routes'
import { useMenuStore } from '@/stores/menu-store'

function LoadingPage() {
  return <div className="p-6 text-sm text-slate-500">加载中...</div>
}

export function AppRouter() {
  const menus = useMenuStore((state) => state.menus)
  const router = useMemo(() => createBrowserRouter(createStaticRoutes(createDynamicRoutes(menus))), [menus])

  return (
    <Suspense fallback={<LoadingPage />}>
      <RouterProvider router={router} />
    </Suspense>
  )
}

