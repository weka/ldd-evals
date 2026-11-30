import { describe, expect, it } from 'vitest'

import { AppError } from './appError'
import { publicMessage } from './publicMessage'

describe('publicMessage', () => {
  it('shows the text of the kind, not the text of the error', () => {
    const err = new AppError('unavailable', 'GET /status failed', {
      cause: new Error('restarting')
    })
    expect(publicMessage(err)).toBe(
      'the fleet service is unavailable; the console tries again on the next poll'
    )
  })

  it('shows the generic text for an error without a kind', () => {
    expect(publicMessage(new Error('raw server text'))).toBe('something went wrong in the console')
  })
})
