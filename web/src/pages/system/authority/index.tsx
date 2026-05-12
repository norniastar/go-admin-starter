import type { ColumnDef } from '@tanstack/react-table'
import { ManagementPage, type ManagementService } from '@/components/crud/management-page'
import { authorityService } from '@/services/authority'
import type { Authority } from '@/types/auth'

const columns: ColumnDef<Authority>[] = [
  { accessorKey: 'authorityId', header: '角色 ID' },
  { accessorKey: 'authorityName', header: '角色名称' },
  { accessorKey: 'parentId', header: '父级角色' },
  { accessorKey: 'defaultRouter', header: '默认路由' },
]

const service: ManagementService<Authority & { id: number }> = {
  getList: (query) =>
    authorityService.getList(query).then((result) => ({
      ...result,
      list: result.list.map((item) => ({ ...item, id: item.authorityId })),
    })),
  create: authorityService.create,
  update: authorityService.update,
  delete: ({ id }) => authorityService.delete({ authorityId: id }),
}

export default function AuthorityPage() {
  return (
    <ManagementPage
      title="角色管理"
      description="维护角色层级，并为角色配置菜单与 API 权限。"
      service={service}
      columns={columns as ColumnDef<Authority & { id: number }>[]}
      fields={[
        { key: 'authorityId', label: '角色 ID', type: 'number' },
        { key: 'authorityName', label: '角色名称' },
        { key: 'parentId', label: '父级角色 ID', type: 'number' },
        { key: 'defaultRouter', label: '默认路由' },
      ]}
    />
  )
}
