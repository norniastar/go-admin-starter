import type { ColumnDef } from '@tanstack/react-table'
import { Badge } from '@/components/ui/badge'
import { ManagementPage } from '@/components/crud/management-page'
import { operationRecordService, type OperationRecord } from '@/services/log'

const columns: ColumnDef<OperationRecord>[] = [
  {
    accessorKey: 'method',
    header: '方法',
    cell: ({ row }) => <Badge variant="outline">{row.original.method}</Badge>,
  },
  { accessorKey: 'path', header: '路径' },
  { accessorKey: 'status', header: '状态' },
  { accessorKey: 'latency', header: '耗时' },
  { accessorKey: 'ip', header: 'IP' },
  { accessorKey: 'createdAt', header: '时间' },
]

export default function OperationRecordPage() {
  return (
    <ManagementPage
      title="操作日志"
      description="查看请求路径、耗时、状态和错误响应。"
      service={operationRecordService}
      columns={columns}
      fields={[]}
    />
  )
}
