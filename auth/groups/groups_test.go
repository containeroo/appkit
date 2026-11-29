package groups

import "testing"

func TestContains(t *testing.T) {
	t.Parallel()

	t.Run("matches exact names with surrounding whitespace", func(t *testing.T) {
		t.Parallel()

		memberships := []string{" admins ", "/team/ops"}
		if !Contains(memberships, "admins") || !Contains(memberships, " /team/ops ") {
			t.Fatal("expected exact group membership")
		}
	})

	t.Run("rejects partial and case insensitive matches", func(t *testing.T) {
		t.Parallel()

		memberships := []string{"admins-extra", "Admins", "/team/admins"}
		if Contains(memberships, "admins") {
			t.Fatal("unexpected group membership")
		}
	})

	t.Run("rejects blank groups", func(t *testing.T) {
		t.Parallel()

		memberships := []string{"", " "}
		if Contains(memberships, "") || Contains(memberships, " ") {
			t.Fatal("blank group matched")
		}
	})
}

func TestContainsAny(t *testing.T) {
	t.Parallel()

	t.Run("matches at least one group", func(t *testing.T) {
		t.Parallel()

		memberships := []string{"operators"}
		if !ContainsAny(memberships, "admins", "operators") || ContainsAny(memberships, "admins", "staff") {
			t.Fatal("unexpected group match")
		}
	})

	t.Run("rejects empty requirements and memberships", func(t *testing.T) {
		t.Parallel()

		memberships := []string{"admins"}
		if ContainsAny(memberships) || ContainsAny(nil, "admins") {
			t.Fatal("empty group list matched")
		}
	})
}

func TestContainsAll(t *testing.T) {
	t.Parallel()

	t.Run("requires every group", func(t *testing.T) {
		t.Parallel()

		memberships := []string{"admins", "operators"}
		if !ContainsAll(memberships, "admins", "operators") || ContainsAll(memberships, "admins", "staff") {
			t.Fatal("unexpected group match")
		}
	})

	t.Run("rejects empty requirements and blank groups", func(t *testing.T) {
		t.Parallel()

		memberships := []string{"admins", ""}
		if ContainsAll(memberships) || ContainsAll(memberships, "admins", "") || ContainsAll(nil, "admins") {
			t.Fatal("empty group matched")
		}
	})
}
