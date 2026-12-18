package main

import "testing"

func TestResolveAddr(t *testing.T) {
	tests := []struct {
		name string
		host string
		port string
		want string
	}{
		{name: "default host and port", host: "", port: "", want: ":8080"},
		{name: "custom port", host: "", port: "9090", want: ":9090"},
		{name: "custom host", host: "127.0.0.1", port: "", want: "127.0.0.1:8080"},
		{name: "custom host and port", host: "0.0.0.0", port: "9090", want: "0.0.0.0:9090"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("HOST", tc.host)
			t.Setenv("PORT", tc.port)
			if got := resolveAddr(); got != tc.want {
				t.Fatalf("resolveAddr() = %q, want %q", got, tc.want)
			}
		})
	}
}
