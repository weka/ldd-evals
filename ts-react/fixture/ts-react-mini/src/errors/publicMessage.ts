import { assertNever } from '../types/assertNever'
import { type ErrorKind, isAppError } from './appError'

function messageFor(kind: ErrorKind): string {
  switch (kind) {
    case 'not-found':
      return 'not found'
    case 'unavailable':
      return 'the fleet service is unavailable; the console tries again on the next poll'
    case 'invalid':
      return 'the fleet service sent data the console cannot read'
    case 'internal':
      return 'something went wrong in the console'
    default:
      return assertNever(kind)
  }
}

/** The text an operator sees for a failed query: fixed per kind, never the error's own text. */
export function publicMessage(err: unknown): string {
  return messageFor(isAppError(err) ? err.kind : 'internal')
}

/** Logs a failed query once, with its cause; the query cache calls it for every query. */
export function reportQueryError(err: unknown): void {
  console.error('query failed', err)
}
