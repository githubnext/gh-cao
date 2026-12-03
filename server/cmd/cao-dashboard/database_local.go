package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"regexp"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/spf13/cobra"

	debuglogger "github.com/githubnext/gh-cao/server/internal/logger"
	"github.com/githubnext/gh-cao/server/internal/postgresconn"
	grants "github.com/githubnext/gh-cao/server/postgres"
)

var localDatabasePassword = regexp.MustCompile(`^[a-f0-9]{64}$`)

var localDatabaseLog = debuglogger.New("cao:dashboard:database-local")

func newLocalDatabaseCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use: "provision-local", Hidden: true, Args: cobra.NoArgs,
		Short: "provision the operator-owned local PostgreSQL container",
	}
	namespace := cmd.Flags().String("namespace", "", "exact local dashboard namespace")
	cmd.RunE = func(cmd *cobra.Command, _ []string) error {
		return provisionLocalDatabase(cmd.Context(), os.Getenv("CAO_DATABASE_ADMIN_URL"),
			os.Getenv("CAO_LOCAL_POSTGRES_RUNTIME_PASSWORD"), *namespace)
	}
	return cmd
}

func provisionLocalDatabase(ctx context.Context, endpoint, password, namespace string) error {
	address, err := parseLocalProvisionTarget(endpoint, password, namespace)
	if err != nil {
		return err
	}
	db, err := sql.Open("pgx", endpoint)
	if err != nil {
		return errors.New("cannot open the managed PostgreSQL administrator")
	}
	defer func() { _ = db.Close() }()
	if err := postgresconn.CheckServerVersion(ctx, db); err != nil {
		return err
	}
	_, err = db.ExecContext(ctx, `
DO $roles$
BEGIN
  IF NOT EXISTS (SELECT FROM pg_roles WHERE rolname='cao_owner') THEN
    CREATE ROLE cao_owner NOLOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOREPLICATION NOBYPASSRLS;
    CREATE ROLE cao_runtime NOLOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOREPLICATION NOBYPASSRLS;
    CREATE ROLE cao_retention NOLOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOREPLICATION NOBYPASSRLS;
    CREATE ROLE cao_evidence NOLOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOREPLICATION NOBYPASSRLS;
    CREATE ROLE cao_dashboard_runtime LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOREPLICATION NOBYPASSRLS IN ROLE cao_runtime;
  END IF;
END
$roles$;
CREATE SCHEMA IF NOT EXISTS cao AUTHORIZATION cao_owner;
REVOKE ALL ON DATABASE cao_dashboard FROM PUBLIC;
GRANT CONNECT, TEMPORARY ON DATABASE cao_dashboard TO cao_runtime;
GRANT TEMPORARY ON DATABASE cao_dashboard TO cao_owner;
REVOKE CREATE ON SCHEMA public FROM PUBLIC;
`)
	if err != nil {
		return errors.New("cannot establish managed PostgreSQL role separation")
	}
	passwordTx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return errors.New("cannot start managed PostgreSQL credential configuration")
	}
	defer func() { _ = passwordTx.Rollback() }()
	if _, err := passwordTx.ExecContext(ctx, "SELECT set_config('cao.local_runtime_password', $1, true)", password); err != nil {
		return errors.New("cannot configure the managed PostgreSQL runtime credential")
	}
	if _, err := passwordTx.ExecContext(ctx, `DO $credential$
BEGIN
  EXECUTE format('ALTER ROLE cao_dashboard_runtime PASSWORD %L', current_setting('cao.local_runtime_password'));
END
$credential$`); err != nil {
		return errors.New("cannot configure the managed PostgreSQL runtime credential")
	}
	if err := passwordTx.Commit(); err != nil {
		return errors.New("cannot configure the managed PostgreSQL runtime credential")
	}
	ownerAddress := localOwnerAddress(address)
	localDatabaseLog.Printf("provisioning managed local PostgreSQL stores: stores=2")
	for _, store := range []string{"canonical", "operational"} {
		if _, err := runDatabaseAction(ctx, ownerAddress, store, namespace, "bootstrap"); err != nil {
			var databaseError *pgconn.PgError
			if errors.As(err, &databaseError) {
				return fmt.Errorf("cannot bootstrap managed PostgreSQL %s storage: %s (%s)", store, databaseError.Message, databaseError.Code)
			}
			return errors.New("cannot bootstrap managed PostgreSQL " + store + " storage")
		}
	}
	owner, err := sql.Open("pgx", ownerAddress)
	if err != nil {
		return errors.New("cannot open the managed PostgreSQL schema owner")
	}
	defer func() { _ = owner.Close() }()
	return applyLocalGrants(ctx, owner)
}

// parseLocalProvisionTarget validates the loopback administrator endpoint, the
// runtime password shape and the namespace before any connection is opened.
func parseLocalProvisionTarget(endpoint, password, namespace string) (*url.URL, error) {
	address, err := url.Parse(endpoint)
	reason := ""
	switch {
	case err != nil || address == nil || address.User == nil:
		reason = "invalid_endpoint"
	case address.Scheme != "postgres":
		reason = "invalid_scheme"
	case address.User.Username() != "cao_bootstrap":
		reason = "invalid_user"
	case address.Path != "/cao_dashboard":
		reason = "invalid_database"
	case net.ParseIP(address.Hostname()) == nil || !net.ParseIP(address.Hostname()).IsLoopback():
		reason = "non_loopback_host"
	case !localDatabasePassword.MatchString(password):
		reason = "invalid_password"
	case strings.TrimSpace(namespace) == "":
		reason = "empty_namespace"
	}
	if reason != "" {
		localDatabaseLog.Printf("local provisioning rejected: reason=%s", reason)
		return nil, errors.New("managed PostgreSQL provisioning requires its local administrator, database, password and namespace")
	}
	return address, nil
}

// localOwnerAddress returns the endpoint rewritten to connect as the schema
// owner role in the cao schema without mutating the administrator address.
func localOwnerAddress(admin *url.URL) string {
	owner := *admin
	parameters := owner.Query()
	parameters.Set("role", "cao_owner")
	parameters.Set("search_path", "cao")
	owner.RawQuery = parameters.Encode()
	return owner.String()
}

// localGrantReplacer binds the psql-style variables of the packaged grant
// contracts to the fixed local runtime roles and the cao schema.
var localGrantReplacer = strings.NewReplacer(`:"schema"`, `"cao"`, `:"runtime"`, `"cao_runtime"`,
	`:"retention"`, `"cao_retention"`, `:"reader"`, `"cao_evidence"`)

// renderLocalGrants returns the contract with every role variable bound.
func renderLocalGrants(contract string) string {
	return localGrantReplacer.Replace(contract)
}

// applyLocalGrants applies the canonical and operational runtime privilege
// contracts as the schema owner, stopping at the first failure.
func applyLocalGrants(ctx context.Context, owner *sql.DB) error {
	contracts := []string{grants.CanonicalGrants, grants.OperationalGrants}
	localDatabaseLog.Printf("applying runtime privilege contracts: contracts=%d", len(contracts))
	for index, contract := range contracts {
		if _, err := owner.ExecContext(ctx, renderLocalGrants(contract)); err != nil {
			localDatabaseLog.Printf("runtime privilege contract failed: index=%d", index)
			return errors.New("cannot apply managed PostgreSQL runtime privilege contracts")
		}
	}
	return nil
}
