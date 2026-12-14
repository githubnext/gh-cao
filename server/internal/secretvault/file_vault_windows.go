//go:build windows

package secretvault

func isReadOnlyFilesystem(string) bool {
	return false
}
