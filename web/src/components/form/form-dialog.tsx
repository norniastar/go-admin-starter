import type { ReactNode } from 'react'
import { Button } from '@/components/ui/button'
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/dialog'

export interface FormDialogProps {
  open: boolean
  title: string
  description?: string
  children: ReactNode
  submitting?: boolean
  onOpenChange: (open: boolean) => void
  onSubmit?: () => void
}

export function FormDialog({ open, title, description, children, submitting, onOpenChange, onSubmit }: FormDialogProps) {
  if (!open) return null

  return (
    <Dialog>
      <div className="fixed inset-0 z-40 bg-slate-950/30" onClick={() => onOpenChange(false)} />
      <DialogContent className="fixed left-1/2 top-1/2 z-50 w-[min(92vw,560px)] -translate-x-1/2 -translate-y-1/2">
        <DialogHeader>
          <DialogTitle>{title}</DialogTitle>
          {description && <DialogDescription>{description}</DialogDescription>}
        </DialogHeader>
        <div className="py-4">{children}</div>
        <DialogFooter>
          <Button variant="outline" onClick={() => onOpenChange(false)}>
            取消
          </Button>
          {onSubmit && (
            <Button onClick={onSubmit} disabled={submitting}>
              保存
            </Button>
          )}
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}

