import type { KnipConfig } from 'knip'

const config: KnipConfig = {
  ignore: ['src/components/ui/**', 'src/components/layout/app-title.tsx'],
  ignoreIssues: { 'src/types/api.ts': ['types'] },
  ignoreDependencies: ['date-fns', '@tanstack/react-table'],
}

export default config
