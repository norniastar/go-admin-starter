import { Navigate, type RouteObject } from 'react-router-dom'
import { AppShell } from '@/components/layout/app-shell'
import { AuthGuard } from '@/components/permission/auth-guard'
import LoginPage from '@/pages/login'
import { NotFound404Page } from '@/pages/error/404'

export function createStaticRoutes(children: RouteObject[] = []): RouteObject[] {
  return [
    {
      path: '/login',
      element: (
        <AuthGuard guestOnly>
          <LoginPage />
        </AuthGuard>
      ),
    },
    {
      path: '/',
      element: (
        <AuthGuard>
          <AppShell />
        </AuthGuard>
      ),
      children: [{ index: true, element: <Navigate to="/dashboard" replace /> }, ...children],
    },
    {
      path: '*',
      element: <NotFound404Page />,
    },
  ]
}
