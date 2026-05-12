import { lazy } from 'react'
import { UnknownComponentPage } from '@/pages/error/unknown-component'

export const routeComponentMap = {
  'dashboard/index': lazy(() => import('@/pages/dashboard')),
  'system/user/index': lazy(() => import('@/pages/system/user')),
  'system/authority/index': lazy(() => import('@/pages/system/authority')),
  'system/menu/index': lazy(() => import('@/pages/system/menu')),
  'system/api/index': lazy(() => import('@/pages/system/api')),
  'system/dictionary/index': lazy(() => import('@/pages/system/dictionary')),
  'system/config/index': lazy(() => import('@/pages/system/config')),
  'system/operation-record/index': lazy(() => import('@/pages/system/operation-record')),
  'system/login-log/index': lazy(() => import('@/pages/system/login-log')),
  'system/file/index': lazy(() => import('@/pages/system/file')),
}

export type RouteComponentKey = keyof typeof routeComponentMap

export function resolveMenuComponent(component: string) {
  return routeComponentMap[component as RouteComponentKey] ?? UnknownComponentPage
}

