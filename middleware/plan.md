# Plan: route trees instead of wrapped handlers

## Why

Today the host registers its own routes and wraps each handler with `guard.RequiresPermission(...).Run(endpoint)`. The resulting `Submission` holds the endpoint's closures, so:

- pending proposals cannot be serialised, and are lost on restart or deploy
- multiple app instances cannot share proposals
- permission strings are written by hand on every route
- `Read` assumes the entity parameter is called `id`
- misconfigured routes are only caught on the first request

## Shape

The library owns the route table. Once set up, it takes route trees and nothing else, and returns a Fiber sub-app that the host mounts.

```go
api := qap.New().
    ReadUserFrom(currentUser).
    LoadPoliciesFrom(policyLookup).
    VerifyEligibilityWith(isMemberOf).
    ComputePercentagesWith(countMembersOf).
    RecordAuditTo(auditTrail).
    Add(iam, library, calendar)

app.Use("/api", api)

var iam = qap.Group("iam",
    qap.Group("user",
        qap.Create(createUser, checkNewUser).RequiresPermission(),
        qap.Param("id",
            qap.Update(updateUser, checkUser, fetchUser).RequiresPermission(),
            qap.Delete(deleteUser, fetchUser).RequiresPermission(),
            qap.Read(userHistory).AllowAuthenticated(),
        ),
    ),
)
```

## Architecture

1. **Setup.** The existing builder chain stays, ending in `Add(trees...)`, which returns a `*fiber.App`. The library never touches the host's router; the host picks the prefix and keeps full control of everything outside it.
2. **Tree.** Nodes are `Group` (fixed segment) and `Param` (path parameter). Leaves are `Read`, `Create`, `Update` and `Delete`. The constructor decides the HTTP method and which fields are allowed, so the rules are enforced by the type system:
   - `Read(handler)`
   - `Create(handler, check)`
   - `Update(handler, check, fetch)`
   - `Delete(handler, fetch)`

   Access is chosen on the leaf: `AllowAnonymous()`, `AllowAuthenticated()`, `AuthenticatedOrRequiresPermission()`, `RequiresPermission()`.
3. **Compile.** `Add` walks the trees once. For every leaf it derives the path and the route key (`iam.user.{id}.update`), which is also the permission name. It panics on duplicates, empty groups or invalid configuration, registers the Fiber handler, and stores the leaf in a registry keyed by route key.
4. **Runtime.** The current guard logic (layer 1) and the propose, vote and settle flow (layers 2 and 3) stay largely unchanged.
5. **Submission.** It stores only data: route key, request snapshot, votes, comments. It never stores closures.
6. **Carry-out.** It looks up the leaf by route key, then runs check, fetch before, execute, fetch after. `fetch` receives the correct parameter because the tree knows its name.
7. **Store.** Now that submissions are plain data, the store becomes a host-supplied interface, in memory by default and a database in production. This makes restarts and multiple instances work.

## Optional

- Generic leaves (`Create[T]`) that decode the body into `T` before the handler runs, removing raw `Body string` parsing from every endpoint.

## Open points

- A batched membership callback (`GroupsOf(user)` or `IsMemberOfAny(user, groups)`) to remove the per-group `IsMemberOf` calls in eligibility checks.
- Indexing pending submissions by route key in the store, instead of scanning everything under the global lock.
- Whether the read, execute, read sequence needs to be atomic for accurate audit diffs.
