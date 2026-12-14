//go:build !windows

package secretvault

import (
	"errors"
	"syscall"
)

const unixWriteAccess = 2 // POSIX W_OK

func isReadOnlyFilesystem(dir string) bool {
	return errors.Is(syscall.Access(dir, unixWriteAccess), syscall.EROFS)
}
