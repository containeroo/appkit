# Trusted proxy

Use proxy authentication only when an upstream proxy strips client-supplied identity headers, sets its own verified headers, and is the request's immediate peer. Appkit does not trust any peer by default.

```go
var deployment config.Proxy
config.RegisterProxy(flags, &deployment)
// Register remaining flags, then parse them.

settings, err := proxy.Resolve(proxy.Options{
    Persisted: persistedProxySettings,
    Overrides: deployment.DeploymentOverrides(flags.Overrides()),
})
if err != nil {
    return err
}

provider, err := proxy.New(settings, "my-auth-gateway", resolveUser)
if err != nil {
    return err
}
```

`resolveUser` maps a verified `auth.ExternalIdentity` to the application's user. Appkit does not own user provisioning, storage, or authorization.

Resolution order is **appkit defaults → explicitly persisted settings → explicitly set CLI or environment flags**. A `proxy.Layer` field is `nil` when absent; a pointer to an empty slice deliberately clears an inherited list. Restrict header names to those your gateway controls.

A sole `*` trusted CIDR permits every valid immediate peer; mixing `*` with other CIDRs is rejected. Wildcard trust does not make forwarded headers safe—network policy must still prevent bypassing the ingress.

Group header names are alternatives in priority order, not a union. Appkit reads all repeated values of the first header with a nonblank value, splits comma-separated memberships, and ignores empty entries. Lower-priority headers are not merged. The ingress must remove or replace **all** configured identity header names and all repeated values.

Import `github.com/containeroo/appkit/auth/groups` and use `groups.Contains(identity.Groups, "admins")`, `groups.ContainsAny(identity.Groups, "admins", "operators")`, or `groups.ContainsAll(identity.Groups, "admins", "operators")` in your application authorization policy. Group matching is exact and case-sensitive; empty requirements never match.

`Authenticate` returns `proxy.ErrUntrustedProxy` when peer trust fails and `proxy.ErrMissingIdentity` when no configured username or email supplies an identity. Both match `auth.ErrUnauthenticated` through `errors.Is`, preserving existing fallback behavior. Configuration and resolver errors are returned unchanged. Applications can log the specific rejection without rechecking trust or reading unverified headers.

## Stable proxy subjects

`--trusted-subject-headers` (or the corresponding `TRUSTED_SUBJECT_HEADERS` environment override) is empty by default. Set it to `X-Auth-Request-Subject` when your gateway forwards the verified provider `sub` claim. A configured list requires a nonblank subject; missing subjects return `proxy.ErrMissingSubject` (matching `auth.ErrUnauthenticated`). The first nonblank configured header wins. Username or email remains required; without subject headers the legacy username/email-derived subject is unchanged. Pass `--trusted-subject-headers=` to explicitly clear inherited subject headers. An empty environment variable is treated as unset by Tinyflags and does not clear persisted settings.

Before enabling this setting, migrate existing application identity links to the verified subjects with an administrator-controlled process. Never automatically link accounts by email or username. Keep the issuer namespace stable. The gateway must sanitize every accepted identity header. `X-Auth-Request-Name` is also recognized as a display name by default. Profile persistence and overrides remain application responsibilities.
