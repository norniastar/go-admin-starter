import type { ColumnDef } from '@tanstack/react-table'
import { Badge } from '@/components/ui/badge'
import { ManagementPage } from '@/components/crud/management-page'
import { configService, type ConfigRecord } from '@/services/config'

const columns: ColumnDef<ConfigRecord>[] = [
  { accessorKey: 'configKey', header: '配置键' },
  { accessorKey: 'configValue', header: '配置值' },
  {
    accessorKey: 'configType',
    header: '类型',
    cell: ({ row }) => <Badge variant="outline">{row.original.configType}</Badge>,
  },
  { accessorKey: 'description', header: '描述' },
]

export default function ConfigPage() {
  return (
    <ManagementPage
      title="配置管理"
      description="维护系统运行配置，支持按 key 查询。"
      service={configService}
      columns={columns}
      fields={[
        { key: 'configKey', label: '配置键' },
        { key: 'configValue', label: '配置值' },
        { key: 'configType', label: '类型' },
        { key: 'description', label: '描述' },
      ]}
    />
  )
}
