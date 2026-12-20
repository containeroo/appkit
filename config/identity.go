package config

import (
	"github.com/containeroo/appkit/auth/proxy"
	"github.com/containeroo/tinyflags"
)

// Proxy contains parsed deployment flags; DeploymentOverrides identifies explicit values.
type Proxy struct {
	// TrustedCIDRs lists allowed immediate peers; a sole "*" explicitly trusts all peers.
	TrustedCIDRs []string
	// SubjectHeaders opt in to a required stable provider subject.
	SubjectHeaders []string
	// UsernameHeaders are the incoming username header names, in priority order.
	UsernameHeaders []string
	// EmailHeaders are the incoming email header names, in priority order.
	EmailHeaders []string
	// DisplayNameHeaders are the incoming display-name header names.
	DisplayNameHeaders []string
	// GroupHeaders are the group membership header names.
	GroupHeaders []string
}

// OIDC holds deployment-managed OIDC secrets and optional runtime overrides.
type OIDC struct {
	// Issuer is the optional issuer override.
	Issuer string
	// ClientID is the optional client ID override.
	ClientID string
	// ClientSecret is the provider-issued OIDC client secret; its format and length depend on the provider.
	ClientSecret tinyflags.Secret
	// SessionSecret protects temporary login state (at least 32 bytes when used) and may be reused by application-managed sessions.
	SessionSecret tinyflags.Secret
	// GroupClaim is the optional external groups claim.
	GroupClaim string
}

// RegisterProxy registers trusted-proxy identity header overrides.
func RegisterProxy(tf *tinyflags.FlagSet, cfg *Proxy) {
	RegisterTrustedProxyCIDRs(tf, cfg)
	RegisterTrustedSubjectHeaders(tf, cfg)
	RegisterTrustedUsernameHeaders(tf, cfg)
	RegisterTrustedEmailHeaders(tf, cfg)
	RegisterTrustedDisplayNameHeaders(tf, cfg)
	RegisterTrustedGroupHeaders(tf, cfg)
}

// RegisterTrustedProxyCIDRs registers trusted proxy CIDRs.
func RegisterTrustedProxyCIDRs(tf *tinyflags.FlagSet, cfg *Proxy) {
	tf.StringSliceVar(&cfg.TrustedCIDRs, "trusted-proxy-cidrs", nil,
		"Trusted ingress peer CIDRs, or * to explicitly trust every peer (unsafe without ingress isolation)").
		Placeholder("CIDR...").
		Section(SectionProxy).
		Value()
}

// RegisterTrustedSubjectHeaders registers the opt-in stable identity headers.
func RegisterTrustedSubjectHeaders(tf *tinyflags.FlagSet, cfg *Proxy) {
	tf.StringSliceVar(&cfg.SubjectHeaders, "trusted-subject-headers", nil,
		"Trusted-proxy stable subject headers (required when configured)").
		Placeholder("SUBJECT-HEADER...").
		Section(SectionProxy).
		AllowEmpty().
		FinalizeAll(func(headers []string) ([]string, error) {
			if len(headers) == 1 && headers[0] == "" {
				return nil, nil
			}
			return headers, nil
		}).
		Value()
}

// RegisterTrustedUsernameHeaders registers trusted username headers.
func RegisterTrustedUsernameHeaders(tf *tinyflags.FlagSet, cfg *Proxy) {
	defaults := proxy.Defaults()
	tf.StringSliceVar(&cfg.UsernameHeaders, "trusted-username-headers",
		defaults.UsernameHeaders,
		"Trusted-proxy username headers").
		Placeholder("USERNAME-HEADER...").
		Section(SectionProxy).
		Value()
}

// RegisterTrustedEmailHeaders registers trusted email headers.
func RegisterTrustedEmailHeaders(tf *tinyflags.FlagSet, cfg *Proxy) {
	defaults := proxy.Defaults()
	tf.StringSliceVar(&cfg.EmailHeaders, "trusted-email-headers",
		defaults.EmailHeaders,
		"Trusted-proxy email headers").
		Placeholder("EMAIL-HEADER...").
		AllowEmpty().
		Section(SectionProxy).
		Value()
}

// RegisterTrustedDisplayNameHeaders registers trusted display name headers.
func RegisterTrustedDisplayNameHeaders(tf *tinyflags.FlagSet, cfg *Proxy) {
	defaults := proxy.Defaults()
	tf.StringSliceVar(&cfg.DisplayNameHeaders, "trusted-display-name-headers",
		defaults.DisplayNameHeaders,
		"Trusted-proxy display name headers").
		Placeholder("DISPLAY-NAME-HEADER...").
		Section(SectionProxy).
		AllowEmpty().
		Value()
}

// RegisterTrustedGroupHeaders registers trusted group headers.
func RegisterTrustedGroupHeaders(tf *tinyflags.FlagSet, cfg *Proxy) {
	defaults := proxy.Defaults()
	tf.StringSliceVar(&cfg.GroupHeaders, "trusted-group-headers",
		defaults.GroupHeaders,
		"Trusted-proxy group headers").
		Placeholder("GROUP-HEADER...").
		AllowEmpty().
		Section(SectionProxy).
		Value()
}

// DeploymentOverrides returns explicitly selected flag or environment settings.
// Values omitted from overrides are inherited from persisted settings and appkit defaults.
// A present key with an empty list intentionally clears that header list.
func (cfg Proxy) DeploymentOverrides(overrides tinyflags.Overrides) proxy.Layer {
	values := overrides.Values()
	var layer proxy.Layer
	if _, ok := values["trusted-proxy-cidrs"]; ok {
		layer.TrustedCIDRs = copyHeaders(cfg.TrustedCIDRs)
	}
	if _, ok := values["trusted-subject-headers"]; ok {
		layer.SubjectHeaders = copyHeaders(cfg.SubjectHeaders)
	}
	if _, ok := values["trusted-username-headers"]; ok {
		layer.UsernameHeaders = copyHeaders(cfg.UsernameHeaders)
	}
	if _, ok := values["trusted-email-headers"]; ok {
		layer.EmailHeaders = copyHeaders(cfg.EmailHeaders)
	}
	if _, ok := values["trusted-display-name-headers"]; ok {
		layer.DisplayNameHeaders = copyHeaders(cfg.DisplayNameHeaders)
	}
	if _, ok := values["trusted-group-headers"]; ok {
		layer.GroupHeaders = copyHeaders(cfg.GroupHeaders)
	}
	return layer
}

// copyHeaders returns a distinct slice pointer, including for explicitly empty lists.
func copyHeaders(headers []string) *[]string {
	cloned := append([]string{}, headers...)
	return &cloned
}

// RegisterOIDC registers OIDC deployment settings with secret masking.
func RegisterOIDC(tf *tinyflags.FlagSet, cfg *OIDC) {
	RegisterOIDCIssuer(tf, cfg)
	RegisterOIDCClientID(tf, cfg)
	RegisterOIDCClientSecret(tf, cfg)
	RegisterOIDCSessionSecret(tf, cfg)
	RegisterOIDCGroupClaim(tf, cfg)
}

// RegisterOIDCIssuer registers the OIDC issuer flag.
func RegisterOIDCIssuer(tf *tinyflags.FlagSet, cfg *OIDC) {
	tf.StringVar(&cfg.Issuer, "oidc-issuer", "", "OpenID Connect issuer override").
		Section(SectionOIDC).
		Placeholder("URL").
		Value()
}

// RegisterOIDCClientID registers the OIDC client ID flag.
func RegisterOIDCClientID(tf *tinyflags.FlagSet, cfg *OIDC) {
	tf.StringVar(&cfg.ClientID, "oidc-client-id", "", "OpenID Connect client ID override").
		Section(SectionOIDC).
		Value()
}

// RegisterOIDCClientSecret registers the OIDC client secret flag.
func RegisterOIDCClientSecret(tf *tinyflags.FlagSet, cfg *OIDC) {
	tf.SecretVar(&cfg.ClientSecret, "oidc-client-secret", tinyflags.Secret{}, "OpenID Connect client secret (provided by the identity provider)").
		Section(SectionOIDC).
		OverriddenValueMaskFn(tinyflags.MaskFirstLast).
		Value()
}

// RegisterOIDCSessionSecret registers the OIDC session secret flag.
func RegisterOIDCSessionSecret(tf *tinyflags.FlagSet, cfg *OIDC) {
	tf.SecretVar(&cfg.SessionSecret, "oidc-session-secret", tinyflags.Secret{}, "OIDC login state secret (at least 32 bytes when used; generate with openssl rand -hex 32)").
		Section(SectionOIDC).
		OverriddenValueMaskFn(tinyflags.MaskFirstLast).
		Validate(tinyflags.
			Optional(tinyflags.MinLength(32))).
		Value()
}

// RegisterOIDCGroupClaim registers the OIDC group claim flag.
func RegisterOIDCGroupClaim(tf *tinyflags.FlagSet, cfg *OIDC) {
	tf.StringVar(&cfg.GroupClaim, "oidc-group-claim", "groups", "External group-membership claim name").
		Section(SectionOIDC).
		Value()
}
