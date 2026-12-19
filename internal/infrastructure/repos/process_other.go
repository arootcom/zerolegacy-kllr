//go:build !unix

package repos

import "os/exec"

// setProcessGroup на системах без групп процессов ничего не делает.
func setProcessGroup(cmd *exec.Cmd) {}

// killGroup останавливает саму команду: группы процессов нет.
func killGroup(cmd *exec.Cmd) error {
	return cmd.Process.Kill()
}
