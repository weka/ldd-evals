/** The time span in which a tenant receives no alerts, as epoch milliseconds. */
export interface MuteWindow {
  readonly tenant: string
  readonly from: number
  readonly until: number
}

/** Reports whether the moment falls inside the window. */
export function covers(window: MuteWindow, moment: number): boolean {
  return window.from <= moment && moment < window.until
}
