import { cn } from '@/lib/utils'
import logoForDarkTheme from './classlab-logo-dark-500.svg'
import logoForLightTheme from './classlab-logo-light-500.svg'

export function Logo({
  className,
  inverse = false,
}: {
  className?: string
  inverse?: boolean
}) {
  const onLight = inverse ? logoForDarkTheme : logoForLightTheme
  const onDark = inverse ? logoForLightTheme : logoForDarkTheme
  return (
    <>
      <img
        src={onLight}
        alt=''
        className={cn('size-6 dark:hidden', className)}
      />
      <img
        src={onDark}
        alt=''
        className={cn('hidden size-6 dark:block', className)}
      />
    </>
  )
}
