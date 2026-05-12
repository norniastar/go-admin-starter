import type { ColumnDef } from '@tanstack/react-table'
import { Badge } from '@/components/ui/badge'
import { ManagementPage } from '@/components/crud/management-page'
import { apiService, type ApiRecord } from '@/services/api'

const columns: ColumnDef<ApiRecord>[] = [
  { accessorKey: 'path', header: '路径' },
  { accessorKey: 'description', header: '描述' },
  { accessorKey: 'apiGroup', header: '分组' },
  {
    accessorKey: 'method',
    header: '方法',
    cell: ({ row }) => <Badge variant="outline">{row.original.method}</Badge>,
  },
]

export default function ApiPage() {
  return (
    <ManagementPage
      title="API 管理"
      description="维护接口路径、请求方法和权限分组。"
      service={apiService}
      columns={columns}
      fields={[
        { key: 'path', label: '路径' },
        { key: 'description', label: '描述' },
        { key: 'apiGroup', label: '分组' },
        { key: 'method', label: '方法' },
      ]}
    />
  )
}
