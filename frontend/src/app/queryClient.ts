import { QueryClient } from '@tanstack/react-query'
import { setMaintenanceListener } from '../api/client'
import { queryKeys } from '../api/hooks'

export const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      refetchOnWindowFocus: false,
      retry: 1,
    },
  },
})

// The first request refused for maintenance is how a player already in the game learns about it (see
// Layout, which then shows MaintenancePage).
setMaintenanceListener((status) => queryClient.setQueryData(queryKeys.maintenance, status))
