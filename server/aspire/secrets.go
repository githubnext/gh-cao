package main

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"

	"apphost/modules/aspire"
)

func randomHex(size int) (string, error) { //nolint:unparam // Callers state each secret length explicitly.
	buffer := make([]byte, size)
	if _, err := rand.Read(buffer); err != nil {
		return "", errors.New("generate local secret")
	}
	return hex.EncodeToString(buffer), nil
}

// generatedSecret is an Aspire-generated secret parameter. Letters and digits
// keep it safe to embed in PostgreSQL URLs without escaping. Persisted values
// live in the AppHost secret store (`aspire secret`), never in source.
func generatedSecret(builder aspire.DistributedApplicationBuilder, name string, persist bool) aspire.ParameterResource {
	return builder.AddParameterWithGeneratedValue(name,
		&aspire.GenerateParameterDefault{MinLength: 32, Lower: true, Upper: true, Numeric: true},
		&aspire.AddParameterWithGeneratedValueOptions{Secret: ptr(true), Persist: ptr(persist)})
}

// rejectLegacyAdminPassword fails when an earlier AppHost left the PostgreSQL
// administrator password in a file. The persistent volume was initialized
// with that value, so silently generating a new one would lock it out.
func rejectLegacyAdminPassword(path string) error {
	switch _, err := os.Stat(path); {
	case errors.Is(err, os.ErrNotExist):
		return nil
	case err != nil:
		return fmt.Errorf("inspect %s: %w", path, err)
	}
	return fmt.Errorf("%s holds the PostgreSQL administrator password from an earlier AppHost; "+
		"move it to the AppHost secret store with "+
		"`aspire secret set Parameters:postgres-password \"$(cat %s)\" --apphost server/aspire/apphost.go`, "+
		"then delete the file", path, path)
}
