import { request } from './request'
import type { UserPreference } from '@/types/auth'

export const preferenceService = {
  getCurrent: () =>
    request<{ preferences: UserPreference }>({ url: '/api/v1/user-preferences/get-current', method: 'get' }),
  updateCurrent: (data: UserPreference) =>
    request<{ preferences: UserPreference }>({ url: '/api/v1/user-preferences/update-current', method: 'put', data }),
}

