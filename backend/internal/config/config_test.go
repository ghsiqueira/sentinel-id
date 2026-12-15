package config

import "testing"

func TestDatabaseURL(t *testing.T) {
	for in, want := range map[string]string{
		"postgres://u:p@localhost:5433/db?sslmode=disable":                        "postgres://u:p@localhost:5433/db?sslmode=disable",
		"postgresql://u:p@x.neon.tech/db?sslmode=require&channel_binding=require": "postgresql://u:p@x.neon.tech/db?sslmode=verify-full",
	} {
		if got := databaseURL(in); got != want {
			t.Errorf("%s: %s", in, got)
		}
	}
}
