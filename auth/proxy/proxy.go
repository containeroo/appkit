// Package proxy accepts externally asserted identities only from explicitly trusted requests.
// Trusted network placement alone is insufficient if the upstream forwards spoofed headers.
package proxy

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/containeroo/appkit/auth"
)

var (
	// ErrUntrustedProxy indicates that the immediate peer failed the trust check.
	ErrUntrustedProxy = fmt.Errorf("untrusted proxy: %w", auth.ErrUnauthenticated)
	// ErrMissingSubject indicates that an explicitly configured subject is absent.
	ErrMissingSubject = fmt.Errorf("missing proxy subject: %w", auth.ErrUnauthenticated)
	// ErrMissingIdentity indicates that no configured username or email header supplied an identity.
	ErrMissingIdentity = fmt.Errorf("missing proxy identity: %w", auth.ErrUnauthenticated)
)

// TrustFunc returns true only when a request came through a verified ingress.
// The ingress must strip client-supplied identity headers and set its own.
type TrustFunc func(*http.Request) bool

// Resolver maps a verified external identity into an application-owned user.
type Resolver[User any] func(context.Context, auth.ExternalIdentity) (User, error)

// Authenticator enforces an ingress trust boundary before reading identity headers.
type Authenticator[User any] struct {
	// Trust validates the immediate upstream. Nil denies all requests.
	Trust TrustFunc
	// Resolve maps the external identity into a local user.
	Resolve Resolver[User]
	// SubjectHeaders opt in to a required stable identity, independently of the username.
	SubjectHeaders []string
	// UsernameHeaders are tried in order until a nonempty value is found.
	UsernameHeaders []string
	// EmailHeaders are optional email-identity header names.
	EmailHeaders []string
	// DisplayNameHeaders are optional human-readable name headers.
	DisplayNameHeaders []string
	// GroupHeaders are tried in priority order; repeated values of the selected header are combined.
	GroupHeaders []string
	// Issuer is a stable deployment-specific namespace for asserted users.
	Issuer string
}

// Validate checks that ingress trust and identity resolution are explicitly configured.
func (a Authenticator[User]) Validate() error {
	if a.Trust == nil || a.Resolve == nil {
		return errors.New("trusted proxy requires trust check and identity resolver")
	}
	if a.Issuer == "" || (len(a.UsernameHeaders) == 0 && len(a.EmailHeaders) == 0) {
		return errors.New("trusted proxy requires issuer and username or email headers")
	}
	return nil
}

// Authenticate converts trusted headers into a verified external identity.
func (a Authenticator[User]) Authenticate(r *http.Request) (User, error) {
	var zero User
	if err := a.Validate(); err != nil {
		return zero, err
	}
	if !a.Trust(r) {
		return zero, ErrUntrustedProxy
	}
	username := firstHeader(r, a.UsernameHeaders)
	email := firstHeader(r, a.EmailHeaders)
	if username == "" {
		username = email
	}
	if username == "" {
		return zero, ErrMissingIdentity
	}
	subject := firstHeader(r, a.SubjectHeaders)
	if len(a.SubjectHeaders) != 0 && subject == "" {
		return zero, ErrMissingSubject
	}
	if subject == "" {
		subject = username
	}
	identity := auth.ExternalIdentity{
		Issuer: a.Issuer, Subject: subject, Username: username,
		Email: email, DisplayName: firstHeader(r, a.DisplayNameHeaders),
		Groups: firstGroups(r, a.GroupHeaders),
	}
	return a.Resolve(r.Context(), identity)
}

// firstHeader returns the first nonempty value from configured header names.
func firstHeader(request *http.Request, headers []string) string {
	for _, name := range headers {
		if value := strings.TrimSpace(request.Header.Get(name)); value != "" {
			return value
		}
	}
	return ""
}

// firstGroups parses all values of the first header with a nonblank value.
// Lower-priority header names are never merged with the selected header.
func firstGroups(request *http.Request, headers []string) []string {
	for _, name := range headers {
		var result []string
		present := false
		for _, value := range request.Header.Values(name) {
			if strings.TrimSpace(value) == "" {
				continue
			}
			present = true
			for group := range strings.SplitSeq(value, ",") {
				if group = strings.TrimSpace(group); group != "" {
					result = append(result, group)
				}
			}
		}
		if present {
			return result
		}
	}

	return nil
}
