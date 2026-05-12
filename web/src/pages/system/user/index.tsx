import type { ColumnDef } from '@tanstack/react-table'
import { Badge } from '@/components/ui/badge'
import { ManagementPage } from '@/components/crud/management-page'
import { userService, type UserRecord } from '@/services/user'

const columns: ColumnDef<UserRecord>[] = [
  { accessorKey: 'username', header: '用户名' },
  { accessorKey: 'nickName', header: '昵称' },
  { accessorKey: 'phone', header: '手机号' },
  { accessorKey: 'email', header: '邮箱' },
  { accessorKey: 'authorityName', header: '角色' },
  {
    accessorKey: 'enable',
    header: '状态',
    cell: ({ row }) => <Badge variant={row.original.enable === 1 ? 'secondary' : 'destructive'}>{row.original.enable === 1 ? '启用' : '禁用'}</Badge>,
  },
]

export default function UserPage() {
  return (
    <ManagementPage
      title="用户管理"
      description="维护后台用户、角色归属和账号状态。"
      service={userService}
      columns={columns}
      fields={[
        { key: 'username', label: '用户名' },
        { key: 'nickName', label: '昵称' },
        { key: 'phone', label: '手机号' },
        { key: 'email', label: '邮箱' },
        { key: 'authorityId', label: '默认角色 ID', type: 'number' },
        { key: 'enable', label: '状态', type: 'number' },
      ]}
    />
  )
}
