# cC11 Grant

What an approved read still lets you read without asking again. [Discovered](../states/discovered.md) carries it when you hold one for the permission; with a grant, read the route with a plain `GET` instead of a [Submit](../layer-2/submit.md). [Read grant](../layer-4/read-grant.md) builds it.

---

**Kind:** concept, `Grant`.

| Field | Type | Meaning |
|---|---|---|
| `readsLeft` | `number \| null` | Reads the grant still covers; `null` when the policy only sets a time. |
| `until` | `number \| null` | Unix time at which the grant ends; `null` when the policy only sets a number of reads. |

---

**Referenced in:**

- [cA11 Read grant](../layer-4/read-grant.md)
- [cC5 Policy settings](policy-settings.md)
- [cS1 Discovered](../states/discovered.md)
