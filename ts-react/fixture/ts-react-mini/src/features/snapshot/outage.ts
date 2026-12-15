import { ApiError, HttpStatus } from '../../services/apiClient'

/**
 * Reports whether a snapshot failed only because the fleet service was busy.
 *
 * Such a device goes back in line for the next tick; any other failure is the
 * caller's to report.
 */
export function serviceBusy(err: unknown): boolean {
  return err instanceof ApiError && err.status === HttpStatus.ServiceUnavailable
}
