import { covers, type MuteWindow } from './mute'

/** Reports whether the alerts of the tenant are held back at the moment. */
export async function isMuted(
  load: () => Promise<MuteWindow | null>,
  moment: number
): Promise<boolean> {
  const window = await load()
  return window !== null && covers(window, moment)
}
