/** The number of alerts a tenant may send in one window, and the number it sent. */
export interface Quota {
  readonly tenant: string
  readonly limit: number
  readonly used: number
}

/** Reports whether the tenant may send n more alerts in this window. */
export function allows(quota: Quota, n: number): boolean {
  return quota.used + n <= quota.limit
}
