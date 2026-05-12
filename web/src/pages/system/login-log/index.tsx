import type { ColumnDef } from '@tanstack/react-table'
import { Badge } from '@/components/ui/badge'
import { ManagementPage } from '@/components/crud/management-page'
import { loginLogService, type LoginLogRecord } from '@/services/log'

const columns: ColumnDef<LoginLogRecord>[] = [
  { accessorKey: 'username', header: '用户名' },
  { accessorKey: 'ip', header: 'IP' },
  { accessorKey: 'address', header: '地址' },
  {
    accessorKey: 'status',
    header: '状态',
    cell: ({ row }) => <Badge variant={row.original.status === 1 ? 'secondary' : 'destructive'}>{row.original.status === 1 ? '成功' : '失败'}</Badge>,
  },
  { accessorKey: 'message', header: '消息' },
  { accessorKey: 'createdAt', header: '时间' },
]

export default function LoginLogPage() {
  return (
    <ManagementPage
      title="登录日志"
      description="审计用户登录来源、结果和客户端信息。"
      service={loginLogService}
      columns={columns}
      fields={[]}
    />
  )
}
