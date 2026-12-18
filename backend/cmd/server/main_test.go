package main

import "testing"

func TestResolveAddr(t *testing.T) {
	t.Run("default port", func(t *testing.T) {
		t.Setenv("PORT", "")
		if got := resolveAddr(); got != ":8080" {
			t.Fatalf("resolveAddr() = %q, want %q", got, ":8080")
		}
	})

	t.Run("custom port", func(t *testing.T) {
		t.Setenv("PORT", "9090")
		if got := resolveAddr(); got != ":9090" {
			t.Fatalf("resolveAddr() = %q, want %q", got, ":9090")
		}
	})
}
