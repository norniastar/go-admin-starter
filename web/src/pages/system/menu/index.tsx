import type { ColumnDef } from '@tanstack/react-table'
import { Badge } from '@/components/ui/badge'
import { ManagementPage, type ManagementService } from '@/components/crud/management-page'
import { menuService } from '@/services/menu'
import type { MenuNode } from '@/types/menu'

const columns: ColumnDef<MenuNode>[] = [
  { accessorKey: 'meta.title', header: '标题' },
  { accessorKey: 'path', header: '路由' },
  { accessorKey: 'component', header: '组件' },
  { accessorKey: 'sort', header: '排序' },
  {
    accessorKey: 'hidden',
    header: '显示',
    cell: ({ row }) => <Badge variant={row.original.hidden ? 'outline' : 'secondary'}>{row.original.hidden ? '隐藏' : '显示'}</Badge>,
  },
]

const service: ManagementService<MenuNode> = {
  getList: (query) =>
    menuService.getList(query).then((result) => ({
      list: result.list,
      total: result.list.length,
      page: 1,
      pageSize: result.list.length || 10,
    })),
  create: menuService.create,
  update: menuService.update,
  delete: menuService.delete,
}

export default function MenuPage() {
  return (
    <ManagementPage
      title="菜单管理"
      description="维护动态路由、组件映射、图标与菜单排序。"
      service={service}
      columns={columns}
      fields={[
        { key: 'parentId', label: '父级菜单 ID', type: 'number' },
        { key: 'path', label: '路由路径' },
        { key: 'name', label: '路由名称' },
        { key: 'component', label: '组件路径' },
        { key: 'sort', label: '排序', type: 'number' },
      ]}
    />
  )
}
