import { Pencil, Trash2 } from 'lucide-react'
import { Button } from '@/components/ui/button'

interface RowActionsProps<T> {
  row: T
  onEdit?: (row: T) => void
  onDelete?: (row: T) => void
}

export function RowActions<T>({ row, onEdit, onDelete }: RowActionsProps<T>) {
  return (
    <div className="flex justify-end gap-1">
      {onEdit && (
        <Button variant="ghost" size="icon" aria-label="编辑" onClick={() => onEdit(row)}>
          <Pencil className="h-4 w-4" />
        </Button>
      )}
      {onDelete && (
        <Button variant="ghost" size="icon" aria-label="删除" onClick={() => onDelete(row)}>
          <Trash2 className="h-4 w-4 text-red-600" />
        </Button>
      )}
    </div>
  )
}

