import type { Answer, PolicyReference, Refused } from './types'

export function readRefusal(answer: Answer): Refused {
  const body = (answer.body ?? {}) as { detail?: string; hint?: string; acceptable_policies?: PolicyReference[]; problems?: Record<string, string[]> }
  return {
    kind: 'refused',
    status: answer.status,
    message: body.detail ?? '',
    hint: body.hint,
    acceptablePolicies: (body.acceptable_policies ?? []).map(({ id, name }) => ({ id, name })),
    problems: body.problems ?? {},
  }
}
