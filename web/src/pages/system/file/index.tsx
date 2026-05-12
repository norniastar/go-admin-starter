import type { ColumnDef } from '@tanstack/react-table'
import { Badge } from '@/components/ui/badge'
import { ManagementPage } from '@/components/crud/management-page'
import { fileService, type FileRecord } from '@/services/file'

const columns: ColumnDef<FileRecord>[] = [
  { accessorKey: 'fileName', header: '文件名' },
  { accessorKey: 'fileType', header: '类型' },
  { accessorKey: 'fileSize', header: '大小' },
  {
    accessorKey: 'storageType',
    header: '存储',
    cell: ({ row }) => <Badge variant="outline">{row.original.storageType}</Badge>,
  },
  {
    accessorKey: 'fileUrl',
    header: 'URL',
    cell: ({ row }) => (
      <a className="text-slate-950 underline" href={row.original.fileUrl} target="_blank" rel="noreferrer">
        打开
      </a>
    ),
  },
]

export default function FilePage() {
  return (
    <ManagementPage
      title="文件管理"
      description="上传、查看和删除本地或对象存储文件。"
      service={fileService}
      columns={columns}
      fields={[
        { key: 'fileName', label: '文件名' },
        { key: 'fileUrl', label: '文件 URL' },
        { key: 'storageType', label: '存储类型' },
      ]}
    />
  )
}
