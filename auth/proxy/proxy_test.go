package proxy

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/containeroo/appkit/auth"
)

func TestProxyTrustBoundary(t *testing.T) {
	trusted := false
	provider := Authenticator[string]{
		Issuer: "internal-proxy", UsernameHeaders: []string{"X-Forwarded-User"},
		GroupHeaders: []string{"X-Forwarded-Groups"},
		Trust:        func(*http.Request) bool { return trusted },
		Resolve: func(_ context.Context, identity auth.ExternalIdentity) (string, error) {
			if identity.Subject != "alice" || len(identity.Groups) != 2 {
				t.Errorf("unexpected identity: %#v", identity)
			}
			return identity.Username, nil
		},
	}
	request := httptest.NewRequest("GET", "/", nil)
	request.Header.Set("X-Forwarded-User", "alice")
	request.Header.Set("X-Forwarded-Groups", "staff")
	request.Header.Add("X-Forwarded-Groups", "operations")
	if _, err := provider.Authenticate(request); !errors.Is(err, auth.ErrUnauthenticated) {
		t.Fatalf("untrusted request accepted: %v", err)
	}
	trusted = true
	user, err := provider.Authenticate(request)
	if err != nil || user != "alice" {
		t.Fatalf("valid identity: %q %v", user, err)
	}
}
func TestProxyRequiresExplicitTrust(t *testing.T) {
	provider := Authenticator[string]{Issuer: "proxy", UsernameHeaders: []string{"X-Forwarded-User"}}
	if err := provider.Validate(); err == nil {
		t.Fatal("missing trust boundary accepted")
	}
}

func TestFirstGroups(t *testing.T) {
	t.Parallel()

	t.Run("combines repeated values of the selected header", func(t *testing.T) {
		t.Parallel()

		request := httptest.NewRequest(http.MethodGet, "/", nil)
		request.Header.Add("X-Groups", " staff, operators, ")
		request.Header.Add("X-Groups", "admins")
		request.Header.Add("X-Fallback-Groups", "unrelated")

		got := firstGroups(request, []string{"X-Groups", "X-Fallback-Groups"})
		if !slices.Equal(got, []string{"staff", "operators", "admins"}) {
			t.Fatalf("unexpected groups: %q", got)
		}
	})

	t.Run("uses the next name when earlier values are blank", func(t *testing.T) {
		t.Parallel()

		request := httptest.NewRequest(http.MethodGet, "/", nil)
		request.Header.Add("X-Groups", " ")
		request.Header.Add("X-Fallback-Groups", "admins")

		if got := firstGroups(request, []string{"X-Groups", "X-Fallback-Groups"}); !slices.Equal(got, []string{"admins"}) {
			t.Fatalf("unexpected groups: %q", got)
		}
	})

	t.Run("does not fall back when the selected header contains only separators", func(t *testing.T) {
		t.Parallel()

		request := httptest.NewRequest(http.MethodGet, "/", nil)
		request.Header.Set("X-Groups", ", ,")
		request.Header.Set("X-Fallback-Groups", "admins")

		if got := firstGroups(request, []string{"X-Groups", "X-Fallback-Groups"}); len(got) != 0 {
			t.Fatalf("unexpected groups: %q", got)
		}
	})

	t.Run("does not read unconfigured headers", func(t *testing.T) {
		t.Parallel()

		request := httptest.NewRequest(http.MethodGet, "/", nil)
		request.Header.Set("X-Groups", "admins")

		if got := firstGroups(request, nil); len(got) != 0 {
			t.Fatalf("unexpected groups: %q", got)
		}
	})
}

func TestAuthenticateErrors(t *testing.T) {
	t.Parallel()

	t.Run("untrusted peer is rejected before identity resolution", func(t *testing.T) {
		t.Parallel()

		calls := 0
		provider := Authenticator[string]{
			Issuer:          "proxy",
			UsernameHeaders: []string{"X-User"},
			Trust: func(*http.Request) bool {
				calls++
				return false
			},
			Resolve: func(context.Context, auth.ExternalIdentity) (string, error) {
				t.Fatal("resolver called for untrusted peer")
				return "", nil
			},
		}
		request := httptest.NewRequest(http.MethodGet, "/", nil)
		request.Header.Set("X-User", "spoofed")

		_, err := provider.Authenticate(request)

		if !errors.Is(err, ErrUntrustedProxy) || !errors.Is(err, auth.ErrUnauthenticated) || errors.Is(err, ErrMissingIdentity) {
			t.Fatalf("unexpected error: %v", err)
		}
		if calls != 1 {
			t.Fatalf("trust checked %d times", calls)
		}
	})

	t.Run("trusted peer without identity returns specific error", func(t *testing.T) {
		t.Parallel()

		provider := Authenticator[string]{
			Issuer:          "proxy",
			UsernameHeaders: []string{"X-User"},
			EmailHeaders:    []string{"X-Email"},
			Trust:           func(*http.Request) bool { return true },
			Resolve: func(context.Context, auth.ExternalIdentity) (string, error) {
				t.Fatal("resolver called without identity")
				return "", nil
			},
		}
		request := httptest.NewRequest(http.MethodGet, "/", nil)
		request.Header.Set("X-User", " ")
		request.Header.Set("X-Email", " ")

		_, err := provider.Authenticate(request)

		if !errors.Is(err, ErrMissingIdentity) || !errors.Is(err, auth.ErrUnauthenticated) || errors.Is(err, ErrUntrustedProxy) {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("resolver errors are not reclassified", func(t *testing.T) {
		t.Parallel()

		failure := errors.New("database unavailable")
		provider := Authenticator[string]{
			Issuer:          "proxy",
			UsernameHeaders: []string{"X-User"},
			Trust:           func(*http.Request) bool { return true },
			Resolve: func(context.Context, auth.ExternalIdentity) (string, error) {
				return "", failure
			},
		}
		request := httptest.NewRequest(http.MethodGet, "/", nil)
		request.Header.Set("X-User", "operator")

		_, err := provider.Authenticate(request)

		if err != failure || errors.Is(err, auth.ErrUnauthenticated) {
			t.Fatalf("unexpected resolver error: %v", err)
		}
	})

	t.Run("configuration errors are not credential rejections", func(t *testing.T) {
		t.Parallel()

		provider := Authenticator[string]{}
		_, err := provider.Authenticate(httptest.NewRequest(http.MethodGet, "/", nil))

		if err == nil || errors.Is(err, auth.ErrUnauthenticated) {
			t.Fatalf("unexpected configuration error: %v", err)
		}
	})
}

func TestStableProxySubject(t *testing.T) {
	t.Parallel()
	cfg := Defaults()
	cfg.TrustedCIDRs = []string{"127.0.0.1/32"}
	cfg.SubjectHeaders = []string{"X-Subject", "X-Auth-Request-Subject"}
	provider, err := New(cfg, "proxy", func(_ context.Context, id auth.ExternalIdentity) (auth.ExternalIdentity, error) { return id, nil })
	if err != nil {
		t.Fatal(err)
	}
	t.Run("stable subject independent of mutable username", func(t *testing.T) {
		t.Parallel()
		r := httptest.NewRequest(http.MethodGet, "/", nil)
		r.RemoteAddr = "127.0.0.1:1234"
		r.Header.Set("X-Auth-Request-Subject", " stable-id ")
		r.Header.Set("X-Auth-Request-User", "alice")
		r.Header.Set("X-Auth-Request-Email", "alice@example.test")
		r.Header.Set("X-Auth-Request-Name", "Alice Example")
		r.Header.Set("X-Auth-Request-Preferred-Username", "alice")
		id, err := provider.Authenticate(r)
		if err != nil || id.Subject != "stable-id" || id.Username != "alice" || id.DisplayName != "Alice Example" {
			t.Fatalf("unexpected identity: %#v %v", id, err)
		}
		r.Header.Set("X-Auth-Request-User", "new-alice")
		id, err = provider.Authenticate(r)
		if err != nil || id.Subject != "stable-id" || id.Username != "new-alice" {
			t.Fatalf("identity changed: %#v %v", id, err)
		}
	})
	t.Run("configured missing subject never falls back", func(t *testing.T) {
		t.Parallel()
		r := httptest.NewRequest(http.MethodGet, "/", nil)
		r.RemoteAddr = "127.0.0.1:1234"
		r.Header.Set("X-Auth-Request-Email", "alice@example.test")
		r.Header.Set("X-Subject", " ")
		if _, err := provider.Authenticate(r); !errors.Is(err, ErrMissingSubject) || !errors.Is(err, auth.ErrUnauthenticated) {
			t.Fatalf("missing subject accepted: %v", err)
		}
	})
	t.Run("untrusted peer never supplies subject", func(t *testing.T) {
		t.Parallel()
		r := httptest.NewRequest(http.MethodGet, "/", nil)
		r.RemoteAddr = "192.0.2.1:1234"
		r.Header.Set("X-Subject", "stable-id")
		r.Header.Set("X-Auth-Request-User", "alice")
		if _, err := provider.Authenticate(r); !errors.Is(err, ErrUntrustedProxy) {
			t.Fatalf("untrusted request accepted: %v", err)
		}
	})
}
