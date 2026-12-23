import { useQuery, type UseQueryResult } from '@tanstack/react-query'

import { apiClient } from '../services/apiClient'
import { fetchSnapshots } from '../services/snapshotsApi'
import { type Snapshot } from '../types/snapshot'

/** The snapshots the service keeps for one device, oldest first. */
export function useSnapshots(deviceId: string): UseQueryResult<Snapshot[]> {
  return useQuery({
    queryKey: ['snapshots', deviceId],
    queryFn: async ({ signal }) => {
      try {
        return await fetchSnapshots(apiClient, deviceId, signal)
      } catch (err) {
        console.error('snapshots: fetch failed', err)
        throw err
      }
    }
  })
}
