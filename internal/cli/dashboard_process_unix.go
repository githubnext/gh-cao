//go:build !windows

package cli

import (
	"errors"
	"os"
	"os/exec"
	"syscall"
)

func configureDashboardProcess(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error {
		err := syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		if errors.Is(err, syscall.ESRCH) {
			return os.ErrProcessDone
		}
		return err
	}
}

func execDashboardRestart(restart *dashboardRestart) error {
	args := dashboardRestartArguments(restart.executable, os.Args[1:], restart.listen)
	env := dashboardRestartEnvironment(os.Environ(), restart.accessToken)
	return syscall.Exec(restart.executable, args, env) // #nosec G204 -- checksum-verified release installed over this executable.
}
