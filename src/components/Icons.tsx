import * as Icons from 'lucide-react'
import type { ComponentType } from 'react'
import type { LucideProps } from 'lucide-react'

export function Icon({ name, ...props }: { name: string } & LucideProps) {
  const IconComponent = Icons[name as keyof typeof Icons] as ComponentType<LucideProps> | undefined
  return IconComponent ? <IconComponent {...props} /> : <Icons.CircleHelp {...props} />
}
