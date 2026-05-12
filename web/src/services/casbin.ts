import { request } from './request'

export interface CasbinPolicyPath {
  path: string
  method: string
}

export const casbinService = {
  getPolicyPaths: (data: { authorityId: number }) =>
    request<{ paths: CasbinPolicyPath[] }>({ url: '/api/v1/casbin/get-policy-paths', method: 'post', data }),
  updatePolicies: (data: { authorityId: number; paths: CasbinPolicyPath[] }) =>
    request<void>({ url: '/api/v1/casbin/update-policies', method: 'post', data }),
}

