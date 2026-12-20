# Configuration

The `config` package registers reusable deployment flags with `tinyflags`; it deliberately does not parse your application's flags or own its top-level configuration. That boundary lets an application keep policy in its own database or configuration layer while accepting explicit operational overrides.

## Available groups

| Group                                             | Purpose                                                                                                                                 |
| ------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------- |
| `RegisterServer`                                  | Application and management listener addresses plus an optional route prefix.                                                            |
| `RegisterLogging`                                 | Text or JSON structured logging and debug level.                                                                                        |
| `RegisterLogFormat`                               | Only the shared text/JSON format flag for CLI commands without server diagnostics.                                                      |
| `RegisterAuthentication`                          | Deployment-owned mode (default `local`), registration (default `false`), recovery login, encryption key, and optional session lifetime. |
| `RegisterAuthenticationOverrides`                 | Optional mode and registration overrides for persisted policy, plus the same recovery, key and session flags.                           |
| `RegisterProxy`                                   | Trusted-proxy CIDRs and identity-header overrides.                                                                                      |
| `RegisterOIDC`                                    | Provider credentials and callback deployment settings.                                                                                  |
| `RegisterPostgres`                                | Optional PostgreSQL connection settings.                                                                                                |
| `RegisterObservability` / `RegisterOpenTelemetry` | Metrics, diagnostics, and OTLP exporter settings.                                                                                       |

## Parse, then finalize

Applications with deployment-owned authentication use regular values. The mode finalizer assigns the parsed enum value; registration is bound directly to a boolean.

```go
var authentication config.Authentication
finishAuthentication := config.RegisterAuthentication(
	flags,
	&authentication,
	config.AuthenticationOptions{RegisterSessionLifetime: true},
)

if err := flags.Parse(os.Args[1:]); err != nil {
	return err
}
finishAuthentication()

// authentication.Mode defaults to auth.ModeLocal.
// authentication.AllowUserRegistration defaults to false.
```

Applications with persisted authentication settings use the override variant instead:

```go
var authentication config.AuthenticationOverrides
finishAuthentication := config.RegisterAuthenticationOverrides(
	flags,
	&authentication,
	config.AuthenticationOptions{},
)

if err := flags.Parse(os.Args[1:]); err != nil {
	return err
}
finishAuthentication()
```

`ModeOverride == nil` means deployment did not select a mode; a non-nil value means it did. Likewise, `AllowRegistrationOverride` preserves the distinction between an omitted flag and an explicit `false`. Both variants use the same flag names and environment variables. Register only one variant per flag set.

Applications can also register only the authentication flags they use:

```go
var authentication config.Authentication
finishMode := config.RegisterAuthMode(flags, &authentication.Mode, auth.ModeLocal)
config.RegisterUserRegistration(flags, &authentication.AllowUserRegistration)
config.RegisterLocalLogin(flags, &authentication.LocalLogin)
// Optionally: config.RegisterEncryptionKey(flags, &authentication.EncryptionKey)
// Optionally: config.RegisterSessionLifetime(flags, &authentication.SessionLifetime, 12*time.Hour)

if err := flags.Parse(os.Args[1:]); err != nil {
	return err
}
finishMode()
```

For persisted policy, use `RegisterAuthModeOverride(flags, &authentication.ModeOverride)` and `RegisterUserRegistrationOverride(flags, &authentication.AllowRegistrationOverride)` with `config.AuthenticationOverrides`; invoke both finalizers after parsing. The other helpers accept ordinary field pointers and work with either struct.

### Migrating from the override-only API

Existing consumers of the previous `Authentication` type and `RegisterAuthentication` override behavior must switch to `AuthenticationOverrides` and `RegisterAuthenticationOverrides` to retain their existing semantics. The individual override helpers now include `Override` in their names. Local login, encryption and session-lifetime helpers now accept pointers to their respective fields instead of the whole struct.

The other groups also have individual registration functions:

- Server: `RegisterRoutePrefix`, `RegisterListenAddress`, `RegisterManagementListenAddress`, and `RegisterPublicURL`. Call the listener finalizers after parsing.
- PostgreSQL: `RegisterDatabaseURL`, `RegisterDatabaseMaxConns`, and `RegisterDatabaseMinIdleConns`.
- Logging: `RegisterLogFormat`, `RegisterDebug`, and `RegisterAccessLog`. Call the format finalizer after parsing.
- Observability: `RegisterDisableMetrics` and `RegisterPerformanceDiagnostics`.
- OpenTelemetry: `RegisterOTelServiceName`, `RegisterOTelEndpoint`, and `RegisterOTelInsecure`. The insecure flag requires the endpoint flag.
- Proxy: `RegisterTrustedProxyCIDRs`, `RegisterTrustedUsernameHeaders`, `RegisterTrustedEmailHeaders`, `RegisterTrustedDisplayNameHeaders`, and `RegisterTrustedGroupHeaders`.
- OIDC: `RegisterOIDCIssuer`, `RegisterOIDCClientID`, `RegisterOIDCClientSecret`, `RegisterOIDCSessionSecret`, and `RegisterOIDCGroupClaim`.

Group helpers remain available; don't register the same flag both individually and through a group.

CLI commands that only need structured output can register the format without adding `--debug` or `--access-log`:

```go
var format logging.LogFormat
finishLogFormat := config.RegisterLogFormat(flags, &format)

if err := flags.Parse(os.Args[1:]); err != nil {
	return err
}
finishLogFormat()
```

## Credential lengths and generation

AppKit registers reusable flags, so the actual environment variable names depend on the application prefix passed to `config.NewFlagSet`.

| Flag                    | Required length and format                                                                  | Generation                |
| ----------------------- | ------------------------------------------------------------------------------------------- | ------------------------- |
| `--oidc-session-secret` | At least 32 literal bytes when using the OIDC flow                                          | `openssl rand -hex 32`    |
| `--oidc-client-secret`  | Identity-provider-specific; no AppKit length restriction                                    | Obtain from the provider  |
| `--encryption-key`      | Standard padded Base64 encoding of exactly 32 bytes; optional when encryption is not needed | `openssl rand -base64 32` |

The OIDC state secret uses the supplied string bytes directly; the hex command yields 64 ASCII characters, not a value to decode. The encryption key is different: AppKit decodes it before constructing AES-256-GCM. The Base64 command yields 44 characters including one trailing `=` (excluding the output newline). Generate separate values and preserve their respective encodings. An empty OIDC session secret may be omitted during flag parsing, but `oidc.New` rejects it if the OIDC flow is initialized. An empty encryption key leaves the cipher unconfigured.

Bootstrap tokens belong to the consuming application: `local.Setup` verifies the configured digest but does not impose a minimum token length. Generate a strong token with `openssl rand -hex 32` and apply the application's validation rules. Browser session tokens are generated by AppKit, not supplied as flags.

## Secrets and logs

`Postgres.URL`, `OIDC.ClientSecret`, `OIDC.SessionSecret`, and `EncryptionKey` on both authentication structs now use `tinyflags.Secret`. Pass a `*tinyflags.Secret` to `RegisterEncryptionKey`. Use `IsZero()` to check for an empty value and `tinyflags.NewSecret(value)` to set one in Go. Formatting redacts the value. Call `Reveal()` only where a consumer needs plaintext, such as `sql.Open("pgx", database.URL.Reveal())`.

Treat deployment configuration as sensitive. The authentication group validates the base64 application encryption key and masks it in help and override output. Use JSON logs in production when they are sent to a log collector; use text logs for local development and direct terminal inspection.

Configuration is deployment input, not an authorization system. Do not expose management endpoints, database settings, or identity-header configuration through public application routes.

## Authentication mode values (v0.6.0)

The accepted modes are `none`, `local`, `oidc`, and `proxy`. The old
`trusted-proxy` mode value and Go constant were removed. Configuration with the
old value fails validation instead of silently switching modes. Applications
with persisted authentication policy must migrate stored mode values before
running the new version; AppKit intentionally does not own application SQL.

Trusted-proxy **header configuration** (including `--trusted-proxy-cidrs`)
remains supported; only the authentication mode alias was removed.

Administrator group configuration belongs to the application. The former `RegisterTrustedAdminGroup`, `RegisterOIDCAdminGroup`, and `AdminGroup` fields have been removed; register your own authorization policy flags instead.
