import type { ColumnDef } from '@tanstack/react-table'
import { Plus, RefreshCw } from 'lucide-react'
import type { ReactNode } from 'react'
import { useEffect, useMemo, useState } from 'react'
import { Button } from '@/components/ui/button'
import { Card, CardContent } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { DataTable } from '@/components/table/data-table'
import { RowActions } from '@/components/table/row-actions'
import { DeleteConfirm } from '@/components/form/delete-confirm'
import { FormDialog } from '@/components/form/form-dialog'
import type { PageResult } from '@/types/common'
import type { SavePayload } from '@/services/crud'

export interface FieldConfig<T> {
  key: keyof T & string
  label: string
  type?: 'text' | 'number' | 'textarea'
}

export interface ManagementService<T> {
  getList: (query: Record<string, unknown>) => Promise<PageResult<T>>
  create?: (data: Partial<T>) => Promise<unknown>
  update?: (data: SavePayload<T>) => Promise<unknown>
  delete?: (params: { id: number }) => Promise<unknown>
}

interface ManagementPageProps<T extends { id: number }> {
  title: string
  description: string
  service: ManagementService<T>
  columns: ColumnDef<T>[]
  fields: FieldConfig<T>[]
  rowActions?: (row: T) => ReactNode
}

export function ManagementPage<T extends { id: number }>({
  title,
  description,
  service,
  columns,
  fields,
  rowActions,
}: ManagementPageProps<T>) {
  const [data, setData] = useState<T[]>([])
  const [total, setTotal] = useState(0)
  const [page, setPage] = useState(1)
  const [keyword, setKeyword] = useState('')
  const [loading, setLoading] = useState(false)
  const [dialogOpen, setDialogOpen] = useState(false)
  const [deleteOpen, setDeleteOpen] = useState(false)
  const [current, setCurrent] = useState<Partial<T> | null>(null)
  const pageSize = 10

  async function load() {
    setLoading(true)
    try {
      const result = await service.getList({ page, pageSize, keyword })
      setData(result.list ?? [])
      setTotal(result.total ?? 0)
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    // eslint-disable-next-line react-hooks/set-state-in-effect, react-hooks/exhaustive-deps
    void load()
  }, [page])

  const tableColumns = useMemo<ColumnDef<T>[]>(
    () => [
      ...columns,
      {
        id: 'actions',
        header: () => <div className="text-right">操作</div>,
        cell: ({ row }) =>
          rowActions ? (
            rowActions(row.original)
          ) : (
            <RowActions
              row={row.original}
              onEdit={
                service.update
                  ? (record) => {
                      setCurrent(record)
                      setDialogOpen(true)
                    }
                  : undefined
              }
              onDelete={
                service.delete
                  ? (record) => {
                      setCurrent(record)
                      setDeleteOpen(true)
                    }
                  : undefined
              }
            />
          ),
      },
    ],
    [columns, rowActions, service.delete, service.update],
  )

  async function save() {
    if (!current) return
    if (current.id && service.update) {
      await service.update(current)
    } else if (service.create) {
      await service.create(current)
    }
    setDialogOpen(false)
    await load()
  }

  async function remove() {
    if (!current?.id || !service.delete) return
    await service.delete({ id: current.id })
    setDeleteOpen(false)
    await load()
  }

  return (
    <section className="space-y-4">
      <div className="flex flex-col justify-between gap-3 sm:flex-row sm:items-center">
        <div>
          <h1 className="text-xl font-semibold tracking-normal text-slate-950">{title}</h1>
          <p className="text-sm text-slate-500">{description}</p>
        </div>
        <div className="flex items-center gap-2">
          <Input
            className="w-48"
            placeholder="搜索"
            value={keyword}
            onChange={(event) => setKeyword(event.target.value)}
            onKeyDown={(event) => {
              if (event.key === 'Enter') void load()
            }}
          />
          <Button variant="outline" size="icon" aria-label="刷新" onClick={load}>
            <RefreshCw className="h-4 w-4" />
          </Button>
          {service.create && (
            <Button
              onClick={() => {
                setCurrent({})
                setDialogOpen(true)
              }}
            >
              <Plus className="h-4 w-4" />
              新增
            </Button>
          )}
        </div>
      </div>

      <DataTable columns={tableColumns} data={data} loading={loading} page={page} pageSize={pageSize} total={total} onPageChange={setPage} />

      <FormDialog open={dialogOpen} title={current?.id ? `编辑${title}` : `新增${title}`} onOpenChange={setDialogOpen} onSubmit={save}>
        <Card className="border-0 shadow-none">
          <CardContent className="space-y-3 p-0">
            {fields.map((field) => (
              <label key={field.key} className="block space-y-1 text-sm">
                <span className="font-medium text-slate-700">{field.label}</span>
                <Input
                  type={field.type === 'number' ? 'number' : 'text'}
                  value={String(current?.[field.key] ?? '')}
                  onChange={(event) => {
                    const fieldValue = field.type === 'number' ? Number(event.target.value) : event.target.value
                    setCurrent((value) => ({ ...((value ?? {}) as Partial<T>), [field.key]: fieldValue }))
                  }}
                />
              </label>
            ))}
          </CardContent>
        </Card>
      </FormDialog>

      <DeleteConfirm open={deleteOpen} onOpenChange={setDeleteOpen} onConfirm={remove} />
    </section>
  )
}
