import type { ReactNode } from 'react'
import { Navigate, useLocation } from 'react-router-dom'
import { useAuthStore } from '@/stores/auth-store'

interface AuthGuardProps {
  children: ReactNode
  guestOnly?: boolean
}

export function AuthGuard({ children, guestOnly = false }: AuthGuardProps) {
  const location = useLocation()
  const accessToken = useAuthStore((state) => state.accessToken)

  if (guestOnly && accessToken) {
    return <Navigate to="/dashboard" replace />
  }

  if (!guestOnly && !accessToken) {
    return <Navigate to="/login" replace state={{ from: location }} />
  }

  return children
}

