import { create } from 'zustand'

interface SessionExpiredState {
  open: boolean
  redirect: string | undefined
  show: (redirect: string) => void
  close: () => void
}

export const useSessionExpiredStore = create<SessionExpiredState>()((set) => ({
  open: false,
  redirect: undefined,
  show: (redirect) =>
    set((state) => (state.open ? state : { open: true, redirect })),
  close: () => set({ open: false, redirect: undefined }),
}))
