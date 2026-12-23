import { http, HttpResponse } from 'msw'
import { describe, expect, it } from 'vitest'

import { AppError } from '../errors/appError'
import { server } from '../test-utils/mocks/server'
import { ApiClient, ApiError } from './apiClient'
import { fetchStatus, parseStatusLine } from './statusApi'

describe('parseStatusLine', () => {
  it('reads the five counts', () => {
    expect(parseStatusLine('devices=5 ready=2 degraded=1 down=1 other=1\n')).toEqual({
      devices: 5,
      ready: 2,
      degraded: 1,
      down: 1,
      other: 1
    })
  })

  it('rejects a line missing a count', () => {
    expect(() => parseStatusLine('devices=5 ready=2')).toThrow('missing degraded')
  })
})

describe('fetchStatus', () => {
  it('throws an unavailable AppError that keeps the failed response as its cause', async () => {
    server.use(http.get('/api/status', () => HttpResponse.text('restarting', { status: 503 })))
    const err = await fetchStatus(new ApiClient()).catch((e: unknown) => e)
    expect(err).toBeInstanceOf(AppError)
    expect((err as AppError).kind).toBe('unavailable')
    expect((err as AppError).cause).toBeInstanceOf(ApiError)
  })

  it('throws an invalid AppError for a line it cannot read', async () => {
    server.use(http.get('/api/status', () => HttpResponse.text('devices=5')))
    const err = await fetchStatus(new ApiClient()).catch((e: unknown) => e)
    expect((err as AppError).kind).toBe('invalid')
  })
})
