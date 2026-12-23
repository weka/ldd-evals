import { AppError } from '../../errors/appError'
import { type ApiClient, ApiError, HttpStatus } from '../../services/apiClient'
import type { Quota } from './quota'

function parseQuota(raw: unknown): Quota {
  const q = raw as Partial<Quota>
  if (typeof q.tenant !== 'string' || typeof q.limit !== 'number' || typeof q.used !== 'number') {
    throw new TypeError('quota: unexpected body')
  }
  return { tenant: q.tenant, limit: q.limit, used: q.used }
}

/**
 * Reads the tenant's quota. A tenant with no quota gives null; any other
 * failure throws an AppError that keeps the original as its cause.
 */
export async function fetchQuota(client: ApiClient, tenant: string): Promise<Quota | null> {
  try {
    return await client.get(`/quota/${encodeURIComponent(tenant)}`, parseQuota)
  } catch (cause) {
    if (cause instanceof ApiError && cause.status === HttpStatus.NotFound) {
      return null
    }
    throw new AppError('unavailable', 'GET /quota failed', { cause })
  }
}
