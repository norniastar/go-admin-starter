import type { InputHTMLAttributes } from 'react'
import { Input } from './input'

export function Calendar(props: InputHTMLAttributes<HTMLInputElement>) {
  return <Input type="date" {...props} />
}

