package auth

import "testing"

func TestModeValid(t *testing.T) {
	t.Parallel()

	t.Run("none", func(t *testing.T) {
		t.Parallel()

		if !ModeNone.Valid() {
			t.Fatal("expected none mode to be valid")
		}
	})

	t.Run("local", func(t *testing.T) {
		t.Parallel()

		if !ModeLocal.Valid() {
			t.Fatal("expected local mode to be valid")
		}
	})

	t.Run("proxy", func(t *testing.T) {
		t.Parallel()

		if !ModeProxy.Valid() {
			t.Fatal("expected proxy mode to be valid")
		}
	})

	t.Run("OIDC", func(t *testing.T) {
		t.Parallel()

		if !ModeOIDC.Valid() {
			t.Fatal("expected OIDC mode to be valid")
		}
	})

	t.Run("empty", func(t *testing.T) {
		t.Parallel()

		if Mode("").Valid() {
			t.Fatal("expected empty mode to be invalid")
		}
	})

	t.Run("unknown", func(t *testing.T) {
		t.Parallel()

		if Mode("unknown").Valid() {
			t.Fatal("expected unknown mode to be invalid")
		}
	})
}

func TestModeExternal(t *testing.T) {
	t.Parallel()

	t.Run("none", func(t *testing.T) {
		t.Parallel()

		if ModeNone.External() {
			t.Fatal("expected none mode not to be external")
		}
	})

	t.Run("local", func(t *testing.T) {
		t.Parallel()

		if ModeLocal.External() {
			t.Fatal("expected local mode not to be external")
		}
	})

	t.Run("proxy", func(t *testing.T) {
		t.Parallel()

		if !ModeProxy.External() {
			t.Fatal("expected proxy mode to be external")
		}
	})

	t.Run("OIDC", func(t *testing.T) {
		t.Parallel()

		if !ModeOIDC.External() {
			t.Fatal("expected OIDC mode to be external")
		}
	})

	t.Run("empty", func(t *testing.T) {
		t.Parallel()

		if Mode("").External() {
			t.Fatal("expected empty mode not to be external")
		}
	})

	t.Run("unknown", func(t *testing.T) {
		t.Parallel()

		if Mode("unknown").External() {
			t.Fatal("expected unknown mode not to be external")
		}
	})
}
