import type { Grant, WireGrant } from './types'

export function readGrant(grant: WireGrant | null | undefined): Grant | null {
  if (!grant) return null
  return { readsLeft: grant.reads_left, until: grant.until }
}
