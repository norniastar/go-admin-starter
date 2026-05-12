export interface MenuMeta {
  title: string
  icon: string
  keepAlive: boolean
}

export interface MenuNode {
  id: number
  parentId: number
  path: string
  name: string
  hidden: boolean
  component: string
  sort: number
  activeName: string
  meta: MenuMeta
  children: MenuNode[]
}

export interface MenusResult {
  menus: MenuNode[]
}

