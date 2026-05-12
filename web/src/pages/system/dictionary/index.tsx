import type { ColumnDef } from '@tanstack/react-table'
import { Badge } from '@/components/ui/badge'
import { ManagementPage } from '@/components/crud/management-page'
import { dictionaryService, type DictionaryRecord } from '@/services/dictionary'

const columns: ColumnDef<DictionaryRecord>[] = [
  { accessorKey: 'name', header: '字典名称' },
  { accessorKey: 'type', header: '字典类型' },
  { accessorKey: 'description', header: '描述' },
  {
    accessorKey: 'status',
    header: '状态',
    cell: ({ row }) => <Badge variant={row.original.status === 1 ? 'secondary' : 'outline'}>{row.original.status === 1 ? '启用' : '禁用'}</Badge>,
  },
]

export default function DictionaryPage() {
  return (
    <ManagementPage
      title="字典管理"
      description="维护业务字典及其明细项。"
      service={dictionaryService}
      columns={columns}
      fields={[
        { key: 'name', label: '字典名称' },
        { key: 'type', label: '字典类型' },
        { key: 'description', label: '描述' },
        { key: 'status', label: '状态', type: 'number' },
      ]}
    />
  )
}
