import { type ReactNode } from 'react'
import { cn } from '@/lib/utils'
import { ProfileDropdown } from '@/components/profile-dropdown'
import { Search } from '@/components/search'
import { NotificationBell } from '@/features/notifications/components/notification-bell'
import { Header } from './header'
import { Main } from './main'

type PageProps = {
  title: string
  barTitle?: string
  description?: ReactNode
  actions?: ReactNode
  aside?: ReactNode
  children: ReactNode
}

export function Page({
  title,
  barTitle,
  description,
  actions,
  aside,
  children,
}: PageProps) {
  const repeatsBar = !description && !actions && !barTitle
  return (
    <>
      <Header fixed>
        <p className='hidden min-w-0 truncate type-section text-fg md:block'>
          {barTitle ?? title}
        </p>
        <Search className='ms-auto' />
        <NotificationBell />
        <ProfileDropdown />
      </Header>
      <Main id='content' tabIndex={-1} className='outline-none'>
        <div
          className={cn(
            'mb-5 flex flex-wrap items-end justify-between gap-4',
            repeatsBar && 'md:mb-0'
          )}
        >
          <div className='min-w-0 space-y-1'>
            <h1
              className={cn(
                'type-page-title text-fg',
                repeatsBar && 'md:sr-only'
              )}
            >
              {title}
            </h1>
            {description && (
              <p className='type-body text-fg-secondary'>{description}</p>
            )}
          </div>
          {aside && <div className='max-w-full shrink-0'>{aside}</div>}
          {actions && (
            <div
              data-slot='page-actions'
              className={cn(
                'flex flex-wrap gap-2',
                'max-md:fixed max-md:inset-x-0 max-md:bottom-0 max-md:z-40 max-md:flex-nowrap max-md:border-t max-md:bg-surface max-md:p-4 max-md:pb-[max(1rem,env(safe-area-inset-bottom))] max-md:*:flex-1'
              )}
            >
              {actions}
            </div>
          )}
        </div>
        {children}
      </Main>
    </>
  )
}
