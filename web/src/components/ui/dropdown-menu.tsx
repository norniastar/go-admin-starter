import type { HTMLAttributes, ReactNode } from 'react'
import { cn } from '@/lib/utils'

export function DropdownMenu({ children }: { children: ReactNode }) {
  return <>{children}</>
}

export function DropdownMenuContent({ className, ...props }: HTMLAttributes<HTMLDivElement>) {
  return <div className={cn('min-w-40 rounded-md border border-slate-200 bg-white p-1 shadow-md', className)} {...props} />
}

export function DropdownMenuItem({ className, ...props }: HTMLAttributes<HTMLDivElement>) {
  return <div className={cn('cursor-pointer rounded-sm px-2 py-1.5 text-sm outline-none hover:bg-slate-100', className)} {...props} />
}

export function DropdownMenuLabel({ className, ...props }: HTMLAttributes<HTMLDivElement>) {
  return <div className={cn('px-2 py-1.5 text-xs font-semibold text-slate-500', className)} {...props} />
}

export function DropdownMenuSeparator({ className, ...props }: HTMLAttributes<HTMLDivElement>) {
  return <div className={cn('-mx-1 my-1 h-px bg-slate-200', className)} {...props} />
}

