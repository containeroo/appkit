package config

import (
	"errors"
	"time"

	"github.com/containeroo/appkit/auth"
	"github.com/containeroo/appkit/secrets"
	"github.com/containeroo/tinyflags"
)

// Authentication holds deployment-managed authentication settings.
type Authentication struct {
	// Mode selects the primary authentication method.
	Mode auth.Mode
	// AllowUserRegistration enables automatic registration of external identities.
	AllowUserRegistration bool
	// LocalLogin allows local recovery login alongside the selected mode.
	LocalLogin bool
	// EncryptionKey is a deployment key for application secrets.
	EncryptionKey tinyflags.Secret
	// SessionLifetime is the optional session duration selected by the application.
	SessionLifetime time.Duration
}

// AuthenticationOverrides holds deployment overrides for database-managed authentication policy.
type AuthenticationOverrides struct {
	// ModeOverride overrides persisted authentication mode only when non-nil.
	ModeOverride *auth.Mode
	// AllowRegistrationOverride overrides persisted registration policy only when non-nil.
	AllowRegistrationOverride *bool
	// LocalLogin allows local recovery login alongside the selected mode.
	LocalLogin bool
	// EncryptionKey is a deployment key for application secrets.
	EncryptionKey tinyflags.Secret
	// SessionLifetime is the optional session duration selected by the application.
	SessionLifetime time.Duration
}

// AuthenticationOptions enables selected optional flags without imposing session policy.
type AuthenticationOptions struct {
	// RegisterSessionLifetime adds --session-lifetime only when enabled.
	RegisterSessionLifetime bool
	// DefaultSessionLifetime defaults to 12 hours if no value is supplied.
	DefaultSessionLifetime time.Duration
}

// RegisterAuthentication registers deployment-managed authentication flags with local mode and registration disabled by default.
// Call the returned finalizer after parsing to assign the selected mode.
func RegisterAuthentication(tf *tinyflags.FlagSet, cfg *Authentication, opts AuthenticationOptions) func() {
	finalizeMode := RegisterAuthMode(tf, &cfg.Mode, auth.ModeLocal)
	RegisterUserRegistration(tf, &cfg.AllowUserRegistration)
	RegisterLocalLogin(tf, &cfg.LocalLogin)
	RegisterEncryptionKey(tf, &cfg.EncryptionKey)
	if opts.RegisterSessionLifetime {
		RegisterSessionLifetime(tf, &cfg.SessionLifetime, opts.DefaultSessionLifetime)
	}
	return finalizeMode
}

// RegisterAuthenticationOverrides registers flags that optionally override persisted authentication policy.
// Call the returned finalizer after parsing to preserve absent overrides and explicit false values.
func RegisterAuthenticationOverrides(tf *tinyflags.FlagSet, cfg *AuthenticationOverrides, opts AuthenticationOptions) func() {
	finalizeMode := RegisterAuthModeOverride(tf, &cfg.ModeOverride)
	finalizeRegistration := RegisterUserRegistrationOverride(tf, &cfg.AllowRegistrationOverride)
	RegisterLocalLogin(tf, &cfg.LocalLogin)
	RegisterEncryptionKey(tf, &cfg.EncryptionKey)
	if opts.RegisterSessionLifetime {
		RegisterSessionLifetime(tf, &cfg.SessionLifetime, opts.DefaultSessionLifetime)
	}
	return func() {
		finalizeMode()
		finalizeRegistration()
	}
}

// RegisterAuthMode registers a regular authentication mode flag with the supplied default.
// Call the returned finalizer after parsing.
func RegisterAuthMode(tf *tinyflags.FlagSet, target *auth.Mode, defaultMode auth.Mode) func() {
	mode := tinyflags.Enum(tf, "auth-mode", defaultMode,
		"Primary authentication mode",
		auth.ModeNone, auth.ModeLocal, auth.ModeProxy, auth.ModeOIDC).
		Section(SectionAuthentication).
		Placeholder("MODE")

	return func() { *target = *mode.Value() }
}

// RegisterAuthModeOverride registers an optional override for persisted authentication mode.
// Call the returned finalizer after parsing.
func RegisterAuthModeOverride(tf *tinyflags.FlagSet, target **auth.Mode) func() {
	mode := tinyflags.Enum(tf, "auth-mode", auth.ModeNone,
		"Emergency override for persisted authentication mode",
		auth.ModeNone, auth.ModeLocal, auth.ModeProxy, auth.ModeOIDC).
		Section(SectionAuthentication).
		Placeholder("MODE")

	return func() {
		if mode.Changed() {
			selected := *mode.Value()
			*target = &selected
		}
	}
}

// RegisterUserRegistration registers a regular external registration flag, disabled by default.
func RegisterUserRegistration(tf *tinyflags.FlagSet, target *bool) {
	tf.BoolVar(target, "allow-user-registration", false,
		"Allow automatic registration of external identities").
		Section(SectionAuthentication).
		Strict()
}

// RegisterUserRegistrationOverride registers an optional override for persisted registration policy.
// Call the returned finalizer after parsing.
func RegisterUserRegistrationOverride(tf *tinyflags.FlagSet, target **bool) func() {
	registrationDefault := false
	registration := tf.BoolVar(&registrationDefault, "allow-user-registration", false,
		"Deployment override for registration of external identities").
		Section(SectionAuthentication).
		Strict()

	return func() {
		if registration.Changed() {
			selected := *registration.Value()
			*target = &selected
		}
	}
}

// RegisterLocalLogin registers the local recovery login flag.
func RegisterLocalLogin(tf *tinyflags.FlagSet, target *bool) {
	tf.BoolVar(target, "local-login", false,
		"Enable local recovery login alongside the selected authentication mode").
		Section(SectionAuthentication).
		Value()
}

// RegisterEncryptionKey registers the application encryption key flag.
func RegisterEncryptionKey(tf *tinyflags.FlagSet, target *tinyflags.Secret) {
	tf.SecretVar(target, "encryption-key", tinyflags.Secret{},
		"Application encryption key (Base64, exactly 32 decoded bytes; generate with openssl rand -base64 32)").
		Section(SectionAuthentication).
		OverriddenValueMaskFn(tinyflags.MaskFirstLast).
		Validate(secrets.ValidateKey).
		Value()
}

// RegisterSessionLifetime registers a positive session lifetime with a default.
// A non-positive default selects 12 hours.
func RegisterSessionLifetime(tf *tinyflags.FlagSet, target *time.Duration, defaultLifetime time.Duration) {
	if defaultLifetime <= 0 {
		defaultLifetime = 12 * time.Hour
	}
	tf.DurationVar(target, "session-lifetime", defaultLifetime,
		"Authentication session lifetime").Section(SectionAuthentication).
		Validate(func(value time.Duration) error {
			if value <= 0 {
				return errors.New("session lifetime must be positive")
			}
			return nil
		}).
		Value()
}
