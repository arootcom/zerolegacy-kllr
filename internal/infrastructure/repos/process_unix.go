//go:build unix

package repos

import (
	"os/exec"
	"syscall"
)

// setProcessGroup помещает команду в собственную группу процессов: так отмену можно
// применить сразу к git и к процессам, которые он запустил.
func setProcessGroup(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
}

// killGroup останавливает группу процессов команды.
func killGroup(cmd *exec.Cmd) error {
	return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
}
