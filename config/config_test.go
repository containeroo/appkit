package config

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/containeroo/appkit/auth"
	"github.com/containeroo/appkit/auth/proxy"
	"github.com/containeroo/appkit/logging"
	"github.com/containeroo/tinyflags"
)

func TestComposableFlagGroups(t *testing.T) {
	tf := NewFlagSet("example", "EXAMPLE", "test")
	tf.SectionOrder(SectionServer, SectionDatabase, SectionAuthentication, SectionOIDC, SectionLogging)
	var server Server
	var database Postgres
	var authentication AuthenticationOverrides
	var logs Logging
	finishServer := RegisterServer(tf, &server, ServerOptions{})
	RegisterPostgres(tf, &database, PostgresOptions{})
	finishAuth := RegisterAuthenticationOverrides(tf, &authentication, AuthenticationOptions{RegisterSessionLifetime: true})
	finishLogs := RegisterLogging(tf, &logs)
	if err := tf.Parse([]string{"--database-url", "postgres://local/test", "--route-prefix", "/example",
		"--auth-mode", "proxy", "--allow-user-registration=false", "--session-lifetime", "24h", "--log-format", "text"}); err != nil {
		t.Fatal(err)
	}
	finishServer()
	finishAuth()
	finishLogs()
	if server.RoutePrefix != "/example" {
		t.Errorf("route prefix: %q", server.RoutePrefix)
	}
	if !strings.Contains(server.ListenAddress, ":8080") {
		t.Errorf("listen: %q", server.ListenAddress)
	}
	if database.URL.Reveal() != "postgres://local/test" {
		t.Errorf("db URL: %q", database.URL)
	}
	if authentication.ModeOverride == nil || *authentication.ModeOverride != auth.ModeProxy {
		t.Errorf("mode: %v", authentication.ModeOverride)
	}
	if authentication.AllowRegistrationOverride == nil || *authentication.AllowRegistrationOverride {
		t.Errorf("false override was lost: %v", authentication.AllowRegistrationOverride)
	}
	if authentication.SessionLifetime != 24*time.Hour {
		t.Errorf("duration: %s", authentication.SessionLifetime)
	}
	if logs.Format != logging.LogFormatText {
		t.Errorf("log format: %q", logs.Format)
	}
}

func TestRegisterLogFormatAddsOnlyTheSharedFormatFlag(t *testing.T) {
	t.Parallel()

	flags := NewFlagSet("example", "EXAMPLE", "test")
	var format logging.LogFormat
	finalize := RegisterLogFormat(flags, &format)

	if err := flags.Parse([]string{"--log-format", "text"}); err != nil {
		t.Fatal(err)
	}
	finalize()

	if format != logging.LogFormatText {
		t.Fatalf("log format = %q, want %q", format, logging.LogFormatText)
	}
}

func TestUnsetOverridesRemainNil(t *testing.T) {
	tf := NewFlagSet("example", "EXAMPLE", "test")
	var cfg AuthenticationOverrides
	finalize := RegisterAuthenticationOverrides(tf, &cfg, AuthenticationOptions{})
	if err := tf.Parse(nil); err != nil {
		t.Fatal(err)
	}
	finalize()
	if cfg.ModeOverride != nil || cfg.AllowRegistrationOverride != nil {
		t.Fatalf("unset flags became overrides: %#v", cfg)
	}
}

// TestProxyDefaultsAreFrameworkOwned checks that flags and the resolver share one source of defaults.
func TestProxyDefaultsAreFrameworkOwned(t *testing.T) {
	flags := NewFlagSet("example", "EXAMPLE", "test")
	var cfg Proxy
	RegisterProxy(flags, &cfg)
	if err := flags.Parse(nil); err != nil {
		t.Fatal(err)
	}
	defaults := proxy.Defaults()
	if !reflect.DeepEqual(cfg.UsernameHeaders, defaults.UsernameHeaders) || !reflect.DeepEqual(cfg.EmailHeaders, defaults.EmailHeaders) {
		t.Fatalf("flag defaults differ from proxy defaults: %#v", cfg)
	}
	layer := cfg.DeploymentOverrides(flags.Overrides())
	if layer.UsernameHeaders != nil || layer.EmailHeaders != nil || layer.TrustedCIDRs != nil {
		t.Fatalf("defaults incorrectly became deployment overrides: %#v", layer)
	}
}

// TestProxyDeploymentOverridesRetainExplicitPresence checks the flag origin-aware adapter.
func TestProxyDeploymentOverridesRetainExplicitPresence(t *testing.T) {
	flags := NewFlagSet("example", "EXAMPLE", "test")
	var cfg Proxy
	RegisterProxy(flags, &cfg)
	if err := flags.Parse([]string{"--trusted-proxy-cidrs=*", "--trusted-email-headers=X-Auth-Request-Email"}); err != nil {
		t.Fatal(err)
	}
	layer := cfg.DeploymentOverrides(flags.Overrides())
	if layer.TrustedCIDRs == nil || !reflect.DeepEqual(*layer.TrustedCIDRs, []string{"*"}) {
		t.Fatalf("CIDR override not detected: %#v", layer)
	}
	if layer.EmailHeaders == nil || !reflect.DeepEqual(*layer.EmailHeaders, []string{"X-Auth-Request-Email"}) {
		t.Fatalf("email override not detected: %#v", layer)
	}
	if layer.UsernameHeaders != nil {
		t.Fatalf("default username headers incorrectly overridden: %#v", layer)
	}
}

func TestIdentityFlagsExcludeAuthorization(t *testing.T) {
	t.Parallel()

	flags := NewFlagSet("example", "EXAMPLE", "test")
	RegisterProxy(flags, new(Proxy))
	RegisterOIDC(flags, new(OIDC))

	err := flags.Parse([]string{"--help"})
	if err == nil {
		t.Fatal("expected help output")
	}
	help := err.Error()
	if strings.Contains(help, "--trusted-admin-group") || strings.Contains(help, "--oidc-admin-group") {
		t.Fatal("application authorization flags are still registered")
	}
	if !strings.Contains(help, "--trusted-group-headers") || !strings.Contains(help, "--oidc-group-claim") {
		t.Fatal("identity group extraction flags are missing")
	}
}

func TestCredentialFlagHelp(t *testing.T) {
	t.Parallel()

	flags := NewFlagSet("example", "EXAMPLE", "test")
	RegisterOIDC(flags, new(OIDC))
	RegisterEncryptionKey(flags, new(tinyflags.Secret))

	err := flags.Parse([]string{"--help"})
	if err == nil {
		t.Fatal("expected help output")
	}
	help := strings.Join(strings.Fields(err.Error()), " ")
	for _, expected := range []string{"at least 32 bytes", "openssl rand -hex 32", "exactly 32 decoded bytes", "openssl rand -base64 32", "provided by the identity provider"} {
		if !strings.Contains(help, expected) {
			t.Errorf("missing credential guidance: %q", expected)
		}
	}
}

func TestSubjectHeaderDeploymentOverrides(t *testing.T) {
	t.Run("opt in from environment", func(t *testing.T) {
		t.Setenv("EXAMPLE__TRUSTED_SUBJECT_HEADERS", "X-Auth-Request-Subject")
		flags := NewFlagSet("example", "EXAMPLE", "test")
		var cfg Proxy
		RegisterProxy(flags, &cfg)
		if err := flags.Parse(nil); err != nil {
			t.Fatal(err)
		}
		layer := cfg.DeploymentOverrides(flags.Overrides())
		if layer.SubjectHeaders == nil || !reflect.DeepEqual(*layer.SubjectHeaders, []string{"X-Auth-Request-Subject"}) {
			t.Fatalf("subject override lost: %#v", layer)
		}
	})
	t.Run("explicit empty clears inherited subject", func(t *testing.T) {
		t.Setenv("EXAMPLE__TRUSTED_SUBJECT_HEADERS", "X-Environment-Subject")
		flags := NewFlagSet("example", "EXAMPLE", "test")
		var cfg Proxy
		RegisterProxy(flags, &cfg)
		if err := flags.Parse([]string{"--trusted-subject-headers="}); err != nil {
			t.Fatal(err)
		}
		layer := cfg.DeploymentOverrides(flags.Overrides())
		if layer.SubjectHeaders == nil || len(*layer.SubjectHeaders) != 0 {
			t.Fatalf("empty override lost: %#v", layer)
		}
		persisted := []string{"X-Persisted-Subject"}
		trustedCIDRs := []string{"127.0.0.1/32"}
		resolved, err := proxy.Resolve(proxy.Options{
			Persisted: proxy.Layer{
				TrustedCIDRs:   &trustedCIDRs,
				SubjectHeaders: &persisted,
			},
			Overrides: layer,
		})
		if err != nil {
			t.Fatal(err)
		}
		if len(resolved.SubjectHeaders) != 0 {
			t.Fatalf("inherited subject was not cleared: %v", resolved.SubjectHeaders)
		}
	})

	t.Run("unset subject inherits persisted headers", func(t *testing.T) {
		t.Setenv("EXAMPLE__TRUSTED_SUBJECT_HEADERS", "")
		flags := NewFlagSet("example", "EXAMPLE", "test")
		var cfg Proxy
		RegisterProxy(flags, &cfg)
		if err := flags.Parse(nil); err != nil {
			t.Fatal(err)
		}
		layer := cfg.DeploymentOverrides(flags.Overrides())
		if layer.SubjectHeaders != nil {
			t.Fatal("unset subject became an override")
		}
		persisted := []string{"X-Persisted-Subject"}
		trustedCIDRs := []string{"127.0.0.1/32"}
		resolved, err := proxy.Resolve(proxy.Options{
			Persisted: proxy.Layer{
				TrustedCIDRs:   &trustedCIDRs,
				SubjectHeaders: &persisted,
			},
			Overrides: layer,
		})
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(resolved.SubjectHeaders, persisted) {
			t.Fatalf("persisted subject headers lost: %v", resolved.SubjectHeaders)
		}
	})
}
