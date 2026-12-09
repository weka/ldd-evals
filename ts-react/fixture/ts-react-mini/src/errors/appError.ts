/** The failures the console tells apart; each kind has one message for the operator. */
export type ErrorKind = 'not-found' | 'unavailable' | 'invalid' | 'internal'

/** A failed call to the fleet API, classified by the module that made the call. */
export class AppError extends Error {
  constructor(
    readonly kind: ErrorKind,
    message: string,
    options: { cause: unknown }
  ) {
    super(message, options)
    this.name = 'AppError'
  }
}

/** Narrows a thrown value to an AppError. */
export function isAppError(e: unknown): e is AppError {
  return e instanceof AppError
}
