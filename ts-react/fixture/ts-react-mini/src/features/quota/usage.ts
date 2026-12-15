import { ApiError, HttpStatus } from '../../services/apiClient'
import { allows, type Quota } from './quota'

/**
 * Reports whether the tenant may send n more alerts. A quota service that is
 * busy lets the alert through, so one slow service never holds alerts back.
 */
export async function canSend(load: () => Promise<Quota | null>, n: number): Promise<boolean> {
  try {
    const quota = await load()
    return quota === null || allows(quota, n)
  } catch (err) {
    if (err instanceof ApiError && err.status === HttpStatus.ServiceUnavailable) {
      return true
    }
    throw err
  }
}
