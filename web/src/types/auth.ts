export interface CurrentUser {
  id: number
  uuid: string
  username: string
  nickName: string
  headerImg: string
  authorityId: number
  phone: string
  email: string
  enable: number
}

export interface Authority {
  authorityId: number
  authorityName: string
  parentId: number
  defaultRouter: string
}

export interface UserPreference {
  themeMode: 'light' | 'dark' | 'system'
  sidebarMode: 'expanded' | 'collapsed'
  layoutMode: 'side' | 'top' | 'mix'
}

export interface LoginPayload {
  username: string
  password: string
}

export interface LoginResult {
  accessToken: string
}

export interface UserInfoResult {
  user: CurrentUser
  authorities: Authority[]
  preferences: UserPreference
}

