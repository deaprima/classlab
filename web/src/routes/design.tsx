import { createFileRoute, notFound } from '@tanstack/react-router'
import { DesignCatalog } from '@/features/design'

export const Route = createFileRoute('/design')({
  beforeLoad: () => {
    if (!import.meta.env.DEV) throw notFound()
  },
  component: DesignCatalog,
})
