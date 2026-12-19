import { Outlet } from '@tanstack/react-router'
import { cn } from '@/lib/utils'
import { SearchProvider } from '@/context/search-provider'
import { SidebarInset, SidebarProvider } from '@/components/ui/sidebar'
import { AppSidebar } from '@/components/layout/app-sidebar'
import { Footer } from '@/components/layout/footer'
import { SkipToMain } from '@/components/skip-to-main'
import { useNotificationStream } from '@/features/notifications/use-notification-stream'

type AuthenticatedLayoutProps = {
  children?: React.ReactNode
}

export function AuthenticatedLayout({ children }: AuthenticatedLayoutProps) {
  useNotificationStream()
  return (
    <SearchProvider>
      {/* The desktop sidebar is fixed: controlled open, so neither Ctrl+B nor a cookie left by the old layout can hide it. */}
      <SidebarProvider open onOpenChange={() => {}}>
        <SkipToMain />
        <AppSidebar />
        <SidebarInset
          className={cn(
            '@container/content',

            'max-md:has-data-[slot=page-actions]:[&>footer]:pb-24',

            'has-data-[layout=fixed]:h-svh',

            'peer-data-[variant=inset]:has-data-[layout=fixed]:h-[calc(100svh-(var(--spacing)*4))]'
          )}
        >
          {children ?? <Outlet />}
          <Footer />
        </SidebarInset>
      </SidebarProvider>
    </SearchProvider>
  )
}
