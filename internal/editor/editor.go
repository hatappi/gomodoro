// Package editor manage EDITOR
package editor

import (
	"context"
	"os"
	"os/exec"
	"strings"
)

// ContentsByLine gets contents edited with editor by line.
func ContentsByLine(ctx context.Context, initialText string) ([]string, error) {
	tmpfile, err := os.CreateTemp("", "gomodoro")
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = os.Remove(tmpfile.Name())
	}()
	defer func() {
		_ = tmpfile.Close()
	}()

	if _, err = tmpfile.WriteString(initialText); err != nil {
		return nil, err
	}

	if err = edit(ctx, tmpfile.Name()); err != nil {
		return nil, err
	}

	b, err := os.ReadFile(tmpfile.Name())
	if err != nil {
		return nil, err
	}

	return strings.Split(string(b), "\n"), nil
}

func edit(ctx context.Context, filepath string) error {
	cmdName := "vi"
	if e := os.Getenv("EDITOR"); e != "" {
		cmdName = e
	}

	//nolint:gosec // Running the user's own editor is the purpose of this function.
	c := exec.CommandContext(ctx, cmdName, filepath)
	c.Stdin = os.Stdin
	c.Stdout = os.Stdout
	c.Stderr = os.Stderr
	return c.Run()
}
