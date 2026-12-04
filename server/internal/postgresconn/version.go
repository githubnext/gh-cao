package postgresconn

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"strings"
)

// MinimumServerMajorVersion is the oldest PostgreSQL release CAO supports.
// The managed dashboard container, deployment templates and CI all use it.
const MinimumServerMajorVersion = 16

// ServerVersionQuerier is satisfied by *sql.DB, *sql.Conn and *sql.Tx.
type ServerVersionQuerier interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// CheckServerVersion fails closed before CAO uses a PostgreSQL server older
// than MinimumServerMajorVersion.
func CheckServerVersion(ctx context.Context, db ServerVersionQuerier) error {
	var setting string
	if err := db.QueryRowContext(ctx, "SELECT current_setting('server_version_num')").Scan(&setting); err != nil {
		return fmt.Errorf("read PostgreSQL server version: %w", err)
	}
	return RequireServerVersion(setting)
}

// RequireServerVersion validates a server_version_num setting such as 160004.
func RequireServerVersion(setting string) error {
	number, err := strconv.Atoi(strings.TrimSpace(setting))
	if err != nil || number <= 0 {
		return fmt.Errorf("PostgreSQL reported an unrecognized server_version_num %q", setting)
	}
	if major := number / 10000; major < MinimumServerMajorVersion {
		version := strconv.Itoa(major)
		if major < 10 {
			version += "." + strconv.Itoa(number/100%100)
		}
		return fmt.Errorf("PostgreSQL %s is older than the required %d; upgrade the server to PostgreSQL %d or newer", version, MinimumServerMajorVersion, MinimumServerMajorVersion)
	}
	return nil
}
