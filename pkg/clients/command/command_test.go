package command

import (
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/jumppad-labs/jumppad/pkg/clients/command/types"
	"github.com/jumppad-labs/jumppad/pkg/clients/logger"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupExecute(t *testing.T) Command {
	return NewCommand(3*time.Second, logger.NewTestLogger(t))
}

func TestExecuteForgroundWithBasicParams(t *testing.T) {
	command := "sh"
	args := []string{"-c", "sleep 1s"}

	if runtime.GOOS == "windows" {
		command = "cmd.exe"
		args = []string{"/c", "dir"}
	}

	e := setupExecute(t)

	p, err := e.Execute(types.CommandConfig{
		Command: command,
		Args:    args,
	})

	assert.NoError(t, err)
	assert.Greater(t, p, 1)
}

func TestExecuteForgroundLongRunningTimesOut(t *testing.T) {
	command := "sh"
	args := []string{"-c", "sleep 10"}

	if runtime.GOOS == "windows" {
		command = "cmd.exe"
		args = []string{"/c", "ping", "192.0.2.1", "-n", "1", "-w", "100000", ">NUL"}
	}

	if runtime.GOOS == "darwin" {
		args = []string{"-c", "sleep 10"}
	}

	e := setupExecute(t)

	p, err := e.Execute(types.CommandConfig{
		Command: command,
		Args:    args,
	})

	assert.Error(t, err)
	assert.Equal(t, ErrorCommandTimeout, err)
	assert.Greater(t, p, 1)
}

func TestExecuteForegroundNonZeroExitReturnsError(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("exit code is not available on Windows after gohup releases the process")
	}

	logFile := filepath.Join(t.TempDir(), "command.log")
	e := setupExecute(t)

	pid, err := e.Execute(types.CommandConfig{
		Command:     "sh",
		Args:        []string{"-c", "echo about to fail; exit 3"},
		LogFilePath: logFile,
	})

	require.Greater(t, pid, 1)
	require.Error(t, err)
	require.Contains(t, err.Error(), "exit code 3")
	require.Contains(t, err.Error(), logFile)
	require.NotContains(t, err.Error(), "about to fail")
}

func TestExecuteForegroundZeroExitReturnsNil(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("exit code is not available on Windows after gohup releases the process")
	}

	e := setupExecute(t)

	pid, err := e.Execute(types.CommandConfig{
		Command: "sh",
		Args:    []string{"-c", "exit 0"},
	})

	require.NoError(t, err)
	require.Greater(t, pid, 1)
}

func TestExecuteBackgroundNonZeroExitReturnsNil(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("exit code is not available on Windows after gohup releases the process")
	}

	e := setupExecute(t)

	timer := time.After(2 * time.Second)
	doneCh := make(chan done)

	go func() {
		pid, err := e.Execute(types.CommandConfig{
			Command:         "sh",
			Args:            []string{"-c", "exit 3"},
			RunInBackground: true,
		})

		doneCh <- done{err: err, pid: pid}
	}()

	select {
	case <-timer:
		t.Fatal("timeout waiting for background command to return")
	case d := <-doneCh:
		require.NoError(t, d.err)
		require.Greater(t, d.pid, 1)
	}
}

func TestExecuteInvalidCommandReturnsError(t *testing.T) {
	e := setupExecute(t)

	_, err := e.Execute(types.CommandConfig{Command: "nocommand"})
	assert.Error(t, err)
}

func TestExecuteBackgroundWithBasicParams(t *testing.T) {
	command := "sh"
	args := []string{"-c", "sleep 10s"}

	if runtime.GOOS == "windows" {
		command = "cmd.exe"
		args = []string{"/c", "dir"}
	}

	e := setupExecute(t)

	timer := time.After(1 * time.Second)
	doneCh := make(chan done)

	go func() {
		p, err := e.Execute(types.CommandConfig{
			Command:         command,
			Args:            args,
			RunInBackground: true,
		})

		doneCh <- done{err: err, pid: p}
	}()

	select {
	case <-timer:
		t.Fatal("Timeout recieved expected command to complete")
	case d := <-doneCh:
		assert.NoError(t, d.err)
		assert.Greater(t, d.pid, 1)
	}
}

func TestKillRemovesProcessWhenRunning(t *testing.T) {
	command := "sh"
	args := []string{"-c", "sleep 10s"}

	if runtime.GOOS == "windows" {
		command = "cmd.exe"
		args = []string{"/c", "ping", "192.0.2.1", "-n", "1", "-w", "100000", ">NUL"}
	}

	e := setupExecute(t)

	timer := time.After(1 * time.Second)
	doneCh := make(chan done)

	go func() {
		p, err := e.Execute(types.CommandConfig{
			Command:         command,
			Args:            args,
			RunInBackground: true,
		})

		doneCh <- done{err: err, pid: p}
	}()

	select {
	case <-timer:
		t.Fatal("Timeout recieved expected command to complete")
	case d := <-doneCh:
		assert.NoError(t, d.err)
		assert.Greater(t, d.pid, 1)

		err := e.Kill(d.pid)
		assert.NoError(t, err)
	}
}
