package main

import (
	"errors"
	"fmt"
	"net"
	"net/netip"
	"net/url"
	"regexp"
	"strings"
)

var databaseName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// externalPostgres is an operator-supplied PostgreSQL server that replaces the
// AppHost's container, for hosts that cannot run containers such as the gh-aw
// agent sandbox. The AppHost never starts, stops, or persists it.
type externalPostgres struct {
	hostPort string
	user     string
	password string
	database string
}

// resolveExternalPostgres reads CAO_ASPIRE_POSTGRES_URL, the bootstrap
// administrator URL of a running server. provision-local accepts only a
// loopback IP literal, so any other host fails here instead of at runtime.
func resolveExternalPostgres(getenv func(string) string) (*externalPostgres, error) {
	raw := strings.TrimSpace(getenv("CAO_ASPIRE_POSTGRES_URL"))
	if raw == "" {
		return nil, nil //nolint:nilnil // A nil server means the AppHost runs its own PostgreSQL container.
	}
	if getenv("CAO_ASPIRE_EPHEMERAL_POSTGRES") != "" {
		return nil, errors.New("CAO_ASPIRE_POSTGRES_URL and CAO_ASPIRE_EPHEMERAL_POSTGRES are alternatives")
	}
	parsed, err := url.Parse(raw)
	if err != nil {
		return nil, errors.New("CAO_ASPIRE_POSTGRES_URL is not a valid URL")
	}
	if parsed.Scheme != "postgres" && parsed.Scheme != "postgresql" {
		return nil, fmt.Errorf("CAO_ASPIRE_POSTGRES_URL scheme must be postgres or postgresql, not %q", parsed.Scheme)
	}
	address, err := netip.ParseAddr(parsed.Hostname())
	if err != nil || !address.IsLoopback() || address.Zone() != "" {
		return nil, fmt.Errorf("CAO_ASPIRE_POSTGRES_URL host must be a loopback IP literal, not %q", parsed.Hostname())
	}
	if parsed.Port() == "" {
		return nil, errors.New("CAO_ASPIRE_POSTGRES_URL must include a port")
	}
	password, hasPassword := parsed.User.Password()
	if parsed.User.Username() == "" || !hasPassword || password == "" {
		return nil, errors.New("CAO_ASPIRE_POSTGRES_URL must include the administrator user and password")
	}
	// Credentials are substituted unescaped into the derived URLs.
	if url.UserPassword(parsed.User.Username(), password).String() != parsed.User.Username()+":"+password {
		return nil, errors.New("CAO_ASPIRE_POSTGRES_URL credentials must not need URL escaping")
	}
	database := strings.TrimPrefix(parsed.Path, "/")
	if !databaseName.MatchString(database) {
		return nil, errors.New("CAO_ASPIRE_POSTGRES_URL must name one database of letters, digits and underscores")
	}
	return &externalPostgres{
		hostPort: net.JoinHostPort(address.String(), parsed.Port()),
		user:     parsed.User.Username(),
		password: password,
		database: database,
	}, nil
}

// connectionFormat returns a RefExpr format for this server. userinfo holds
// the verbs for the user and password parameters, so secrets stay out of the
// format string; the address and database were validated to contain no verbs.
func (p *externalPostgres) connectionFormat(userinfo, query string) string {
	return "postgres://" + userinfo + "@" + p.hostPort + "/" + p.database + "?" + query
}
