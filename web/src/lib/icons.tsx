import {
  BookOpen,
  Database,
  FileArchive,
  Gauge,
  KeyRound,
  LayoutDashboard,
  ListTree,
  Menu as MenuIcon,
  Moon,
  PanelLeft,
  Route,
  Settings,
  Shield,
  Sun,
  UserCog,
  Users,
} from 'lucide-react'
import type { LucideIcon } from 'lucide-react'

export const icons = {
  BookOpen,
  Database,
  FileArchive,
  Gauge,
  KeyRound,
  LayoutDashboard,
  ListTree,
  Menu: MenuIcon,
  Moon,
  PanelLeft,
  Route,
  Settings,
  Shield,
  Sun,
  UserCog,
  Users,
} satisfies Record<string, LucideIcon>

export function getIcon(name: string): LucideIcon {
  return icons[name as keyof typeof icons] ?? Gauge
}
