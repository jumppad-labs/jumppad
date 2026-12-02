//go:build !windows

package command

import (
	"errors"
	"fmt"
	"os"
)

// foregroundExitError reaps a foreground process started by gohup and returns
// an error when it exits non-zero.
//
// gohup releases the child and its status values do not include an exit code.
// On non-Windows platforms the process is still this process's child, so Wait
// returns the code. Windows cannot do this: Release closes the only process
// handle, and that platform has its own implementation.
func foregroundExitError(pid int, logPath string) error {
	if pid <= 0 {
		return fmt.Errorf("unable to determine command exit code for pid %d", pid)
	}

	proc, err := os.FindProcess(pid)
	if err != nil {
		return fmt.Errorf("unable to find command process %d: %w", pid, err)
	}

	state, err := proc.Wait()
	if err != nil {
		return fmt.Errorf("unable to determine command exit code: %w", err)
	}

	code := state.ExitCode()
	if code == 0 {
		return nil
	}

	message := fmt.Sprintf("command exited with exit code %d", code)
	if logPath != "" {
		message = fmt.Sprintf("%s, log file: %s", message, logPath)
	}

	return errors.New(message)
}
