package main

import "testing"

func TestResolveExternalPostgres(t *testing.T) {
	env := func(values map[string]string) func(string) string {
		return func(name string) string { return values[name] }
	}
	none, err := resolveExternalPostgres(env(nil))
	if err != nil || none != nil {
		t.Fatalf("unset URL: got %v, %v; want the container", none, err)
	}

	server, err := resolveExternalPostgres(env(map[string]string{ // #nosec G101 -- Synthetic loopback fixture, not a credential.
		"CAO_ASPIRE_POSTGRES_URL": "postgresql://cao_bootstrap:s3cret@127.0.0.1:55432/cao_dashboard?sslmode=disable",
	}))
	if err != nil {
		t.Fatal(err)
	}
	if server.user != "cao_bootstrap" || server.password != "s3cret" {
		t.Fatalf("credentials: got %q/%q", server.user, server.password)
	}
	if got, want := server.connectionFormat("cao_dashboard_runtime:%s", "search_path=cao"), // #nosec G101 -- Synthetic loopback fixture, not a credential.
		"postgres://cao_dashboard_runtime:%s@127.0.0.1:55432/cao_dashboard?search_path=cao"; got != want {
		t.Fatalf("runtime format: got %q, want %q", got, want)
	}
	ipv6, err := resolveExternalPostgres(env(map[string]string{"CAO_ASPIRE_POSTGRES_URL": "postgres://u:p@[::1]:5432/db"})) // #nosec G101 -- Synthetic fixture, not a credential.
	if err != nil || ipv6.hostPort != "[::1]:5432" {
		t.Fatalf("IPv6 loopback: got %v, %v", ipv6, err)
	}

	for name, values := range map[string]map[string]string{
		"non-loopback host":  {"CAO_ASPIRE_POSTGRES_URL": "postgres://u:p@10.0.0.5:5432/db"},  // #nosec G101 -- Synthetic fixture, not a credential.
		"hostname":           {"CAO_ASPIRE_POSTGRES_URL": "postgres://u:p@localhost:5432/db"}, // #nosec G101 -- Synthetic fixture, not a credential.
		"missing port":       {"CAO_ASPIRE_POSTGRES_URL": "postgres://u:p@127.0.0.1/db"},      // #nosec G101 -- Synthetic fixture, not a credential.
		"missing password":   {"CAO_ASPIRE_POSTGRES_URL": "postgres://u@127.0.0.1:5432/db"},
		"missing database":   {"CAO_ASPIRE_POSTGRES_URL": "postgres://u:p@127.0.0.1:5432/"},                                            // #nosec G101 -- Synthetic fixture, not a credential.
		"format verb in db":  {"CAO_ASPIRE_POSTGRES_URL": "postgres://u:p@127.0.0.1:5432/a%25s"},                                       // #nosec G101 -- Synthetic fixture, not a credential.
		"escaped password":   {"CAO_ASPIRE_POSTGRES_URL": "postgres://u:p%40x@127.0.0.1:5432/db"},                                      // #nosec G101 -- Synthetic fixture, not a credential.
		"wrong scheme":       {"CAO_ASPIRE_POSTGRES_URL": "mysql://u:p@127.0.0.1:5432/db"},                                             // #nosec G101 -- Synthetic fixture, not a credential.
		"ephemeral conflict": {"CAO_ASPIRE_POSTGRES_URL": "postgres://u:p@127.0.0.1:5432/db", "CAO_ASPIRE_EPHEMERAL_POSTGRES": "true"}, // #nosec G101 -- Synthetic fixture, not a credential.
	} {
		if _, err := resolveExternalPostgres(env(values)); err == nil {
			t.Errorf("%s was accepted", name)
		}
	}
}
