import type { InputHTMLAttributes } from 'react'
import { cn } from '@/lib/utils'

export function Switch({ className, ...props }: InputHTMLAttributes<HTMLInputElement>) {
  return (
    <input
      type="checkbox"
      role="switch"
      className={cn('h-5 w-9 cursor-pointer appearance-none rounded-full bg-slate-200 transition checked:bg-slate-950', className)}
      {...props}
    />
  )
}

