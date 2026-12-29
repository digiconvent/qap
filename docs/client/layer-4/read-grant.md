# cA11 Read grant

Turns the grant as the server sends it into a [Grant](../concepts/grant.md), or `null` when the server sends none. Used by [Discover](../layer-2/discover.md).

---

**Kind:** atomic part, `readGrant(grant)`.

| Server field | Becomes |
|---|---|
| `reads_left` | `readsLeft` |
| `until` | `until` |
| missing or `null` grant | `null` |

---

**Referenced in:**

- [cC11 Grant](../concepts/grant.md)
