//go:build windows

package command

// foregroundExitError reports a non-zero foreground exit.
//
// On Windows, gohup Start calls Process.Release, which closes the only
// process handle. After the process exits, opening it again fails, so the
// exit code cannot be recovered. Returning nil keeps the previous Windows
// behavior.
func foregroundExitError(int, string) error {
	return nil
}
