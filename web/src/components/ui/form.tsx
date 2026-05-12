import type { HTMLAttributes, LabelHTMLAttributes } from 'react'
import { cn } from '@/lib/utils'
import { Label } from './label'

export function Form({ className, ...props }: HTMLAttributes<HTMLFormElement>) {
  return <form className={cn('space-y-4', className)} {...props} />
}

export function FormItem({ className, ...props }: HTMLAttributes<HTMLDivElement>) {
  return <div className={cn('space-y-2', className)} {...props} />
}

export function FormLabel(props: LabelHTMLAttributes<HTMLLabelElement>) {
  return <Label {...props} />
}

export function FormMessage({ className, ...props }: HTMLAttributes<HTMLParagraphElement>) {
  return <p className={cn('text-sm text-red-600', className)} {...props} />
}

