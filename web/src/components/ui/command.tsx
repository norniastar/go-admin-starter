import type { HTMLAttributes, InputHTMLAttributes } from 'react'
import { cn } from '@/lib/utils'

export function Command({ className, ...props }: HTMLAttributes<HTMLDivElement>) {
  return <div className={cn('rounded-md border border-slate-200 bg-white text-slate-950', className)} {...props} />
}

export function CommandInput({ className, ...props }: InputHTMLAttributes<HTMLInputElement>) {
  return <input className={cn('h-10 w-full border-b border-slate-200 px-3 text-sm outline-none', className)} {...props} />
}

export function CommandList({ className, ...props }: HTMLAttributes<HTMLDivElement>) {
  return <div className={cn('max-h-72 overflow-auto p-1', className)} {...props} />
}

export function CommandItem({ className, ...props }: HTMLAttributes<HTMLDivElement>) {
  return <div className={cn('cursor-pointer rounded-sm px-2 py-1.5 text-sm hover:bg-slate-100', className)} {...props} />
}

export function CommandEmpty({ className, ...props }: HTMLAttributes<HTMLDivElement>) {
  return <div className={cn('py-6 text-center text-sm text-slate-500', className)} {...props} />
}

