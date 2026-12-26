import { AppError } from '../../errors/appError'
import { type ApiClient, ApiError, HttpStatus } from '../../services/apiClient'
import type { MuteWindow } from './mute'

function parseMuteWindow(raw: unknown): MuteWindow {
  const w = raw as Partial<MuteWindow>
  if (typeof w.tenant !== 'string' || typeof w.from !== 'number' || typeof w.until !== 'number') {
    throw new TypeError('mute: unexpected body')
  }
  return { tenant: w.tenant, from: w.from, until: w.until }
}

/**
 * Reads the tenant's mute window. A tenant with no window gives null; any other
 * failure throws an AppError that keeps the original as its cause.
 */
export async function fetchMuteWindow(
  client: ApiClient,
  tenant: string
): Promise<MuteWindow | null> {
  try {
    return await client.get(`/mute/${encodeURIComponent(tenant)}`, parseMuteWindow)
  } catch (cause) {
    if (cause instanceof ApiError && cause.status === HttpStatus.NotFound) {
      return null
    }
    throw new AppError('unavailable', 'GET /mute failed', { cause })
  }
}
