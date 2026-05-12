export interface ApiResponse<T> {
  code: number
  data: T
  msg: string
}

export interface PageQuery {
  page?: number
  pageSize?: number
  keyword?: string
}

export interface PageResult<T> {
  list: T[]
  total: number
  page: number
  pageSize: number
}

export interface Option<T extends string | number = string | number> {
  label: string
  value: T
}

