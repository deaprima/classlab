import { create } from 'zustand'

export const useNotificationStreamStore = create<{
  connected: boolean
  setConnected: (connected: boolean) => void
}>()((set) => ({
  connected: false,
  setConnected: (connected) => set({ connected }),
}))
