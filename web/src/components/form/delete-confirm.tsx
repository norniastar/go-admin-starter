import { Button } from '@/components/ui/button'
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/dialog'

interface DeleteConfirmProps {
  open: boolean
  title?: string
  description?: string
  loading?: boolean
  onOpenChange: (open: boolean) => void
  onConfirm: () => void
}

export function DeleteConfirm({
  open,
  title = '确认删除',
  description = '删除后数据不可恢复，请确认是否继续。',
  loading,
  onOpenChange,
  onConfirm,
}: DeleteConfirmProps) {
  if (!open) return null

  return (
    <Dialog>
      <div className="fixed inset-0 z-40 bg-slate-950/30" onClick={() => onOpenChange(false)} />
      <DialogContent className="fixed left-1/2 top-1/2 z-50 w-[min(92vw,420px)] -translate-x-1/2 -translate-y-1/2">
        <DialogHeader>
          <DialogTitle>{title}</DialogTitle>
          <DialogDescription>{description}</DialogDescription>
        </DialogHeader>
        <DialogFooter>
          <Button variant="outline" onClick={() => onOpenChange(false)}>
            取消
          </Button>
          <Button variant="destructive" disabled={loading} onClick={onConfirm}>
            确认删除
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}

