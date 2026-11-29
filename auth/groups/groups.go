// Package groups provides exact, case-sensitive group membership checks.
// It does not assign application roles or permissions.
package groups

import (
	"slices"
	"strings"
)

// Contains reports whether memberships contain group, ignoring surrounding whitespace.
// Blank group names never match.
func Contains(memberships []string, group string) bool {
	group = strings.TrimSpace(group)
	if group == "" {
		return false
	}

	return slices.ContainsFunc(memberships, func(value string) bool {
		return strings.TrimSpace(value) == group
	})
}

// ContainsAny reports whether at least one requested group matches.
// An empty list never matches.
func ContainsAny(memberships []string, required ...string) bool {
	return slices.ContainsFunc(required, func(group string) bool {
		return Contains(memberships, group)
	})
}

// ContainsAll reports whether every requested group matches.
// An empty list never matches, so missing requirements cannot grant access.
func ContainsAll(memberships []string, required ...string) bool {
	return len(required) > 0 && !slices.ContainsFunc(required, func(group string) bool {
		return !Contains(memberships, group)
	})
}
