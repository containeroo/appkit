# OIDC

`auth/oidc` performs an authorization-code flow with PKCE, verifies the ID token, and returns an `auth.ExternalIdentity`. Your application resolves that identity and creates its own session.

```go
flow, err := oidc.New(ctx, oidc.Config{
    Issuer:       "https://id.example.com",
    ClientID:     "appkit-example",
    ClientSecret: clientSecret,
    StateSecret:  stateSecret, // at least 32 bytes
    CallbackURL:  "https://app.example.com/auth/callback",
})
if err != nil {
    return err
}

// Login handler: flow.Begin(w, r, "/")
// Callback handler: identity, next, err := flow.Complete(w, r)
```

## Credentials

`StateSecret` must contain at least 32 bytes. Generate an independent deployment secret with:

```sh
openssl rand -hex 32
```

The command yields 64 hexadecimal ASCII characters from 32 random bytes. Supply the literal string to `StateSecret` or `--oidc-session-secret`; AppKit uses those bytes directly for HMAC signing and does not hex- or Base64-decode them. Store it in a secret manager. The flag may be omitted when OIDC is unused; initializing an OIDC flow requires a valid state secret. `ClientSecret` (or `--oidc-client-secret`) is obtained from your identity provider and has no AppKit-specific length requirement. Do not reuse it as the state secret.

Use HTTPS for the callback in deployed environments. HTTP callbacks are accepted only for `localhost`, `127.0.0.1`, and `::1` development targets. The requested post-login destination is restricted to a local path.

Set `GroupClaim` to the ID-token claim containing group memberships if your application needs them. Appkit does not decide which groups grant application access.

Import `github.com/containeroo/appkit/auth/groups` and use `groups.Contains(identity.Groups, "admins")`, `groups.ContainsAny(identity.Groups, "admins", "operators")`, or `groups.ContainsAll(identity.Groups, "admins", "operators")` in your application authorization policy. Group matching is exact and case-sensitive; empty requirements never match.
