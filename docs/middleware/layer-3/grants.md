# B12 Grants

A grant lets the [Author](../concepts/author.md) of an approved [Sensitive read](../concepts/sensitive-read.md) read the same [Permission](../layer-4/permission.md) again without asking anew. Its [Policy](../concepts/policy.md) sets how far the grant reaches: a number of reads, the approved one included, or a number of seconds during which the author may read as often as they like. A policy without either gives no grant, so every read is a new submission. Grants live in memory, so a restart starts without any.

---

**Kind:** built from atomic parts.

| Operation | Does |
|---|---|
| give | After [Execution](execution.md) of a `GET` submission whose result has a `2xx` status, stores a grant for its author and permission, when the policy sets `read count` or `read seconds` |
| find | Returns the grant the user holds for one of the permissions, for [Discover](../layer-2/discover.md), without using it |
| use | Uses one read of the grant the user holds for one of the permissions, for a plain `GET` on a [QAP endpoint](../layer-1/qap-endpoint.md) that requires permission |

A grant counts per user and per resolved permission, so `library.123.read` and `library.456.read` are separate grants. A grant whose reads are used up, or whose time has passed, is removed the next time it is looked up. A new approved read replaces the grant the author held for that permission. Every operation is safe when many requests arrive at the same time.

| Field | Meaning |
|---|---|
| reads left | Reads the grant still covers, or `null` when the policy only sets a time |
| until | Unix time at which the grant ends, or `null` when the policy only sets a number of reads |

---

**Referenced in:**

- [B5 Execution](execution.md)
- [C5 Policy](../concepts/policy.md)
- [C9 Sensitive read](../concepts/sensitive-read.md)
- [E1 QAP endpoint](../layer-1/qap-endpoint.md)
- [I1 Discover](../layer-2/discover.md)
