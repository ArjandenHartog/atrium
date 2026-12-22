import {
  Bookmark,
  Briefcase,
  Coffee,
  Flag,
  GraduationCap,
  Heart,
  Home,
  Music,
  Plane,
  ShoppingBag,
  Star,
  Sun,
  Tag,
  Users,
  Zap,
  type LucideIcon,
} from 'lucide-react'

/** The icons a label can have. The label stores the name; anything unknown shows a tag. */
export const LABEL_ICONS: { name: string; label: string; Icon: LucideIcon }[] = [
  { name: 'tag', label: 'Tag', Icon: Tag },
  { name: 'briefcase', label: 'Work', Icon: Briefcase },
  { name: 'home', label: 'Home', Icon: Home },
  { name: 'users', label: 'People', Icon: Users },
  { name: 'heart', label: 'Heart', Icon: Heart },
  { name: 'star', label: 'Star', Icon: Star },
  { name: 'sun', label: 'Sun', Icon: Sun },
  { name: 'graduation-cap', label: 'School', Icon: GraduationCap },
  { name: 'shopping-bag', label: 'Shopping', Icon: ShoppingBag },
  { name: 'plane', label: 'Travel', Icon: Plane },
  { name: 'music', label: 'Music', Icon: Music },
  { name: 'coffee', label: 'Coffee', Icon: Coffee },
  { name: 'flag', label: 'Flag', Icon: Flag },
  { name: 'bookmark', label: 'Bookmark', Icon: Bookmark },
  { name: 'zap', label: 'Urgent', Icon: Zap },
]

export function LabelIcon({ name, size = 16 }: { name: string; size?: number }) {
  const Icon = LABEL_ICONS.find((i) => i.name === name)?.Icon ?? Tag
  return <Icon size={size} aria-hidden="true" />
}
