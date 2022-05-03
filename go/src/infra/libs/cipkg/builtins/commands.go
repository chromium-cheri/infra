package builtins

import (
	"context"
	"fmt"
	"os/exec"

	"github.com/google/shlex"
)

const CommandsBuilder = BuiltinBuilderPrefix + "commands"

func commands(ctx context.Context, cmd *exec.Cmd) error {
	for _, raw := range cmd.Args[1:] {
		args, err := shlex.Split(raw)
		if err != nil {
			return fmt.Errorf("parse command failed: %s: %w", raw, err)
		}
		c := exec.CommandContext(ctx, args[0], args[1:]...)
		c.Env = cmd.Env
		c.Dir = cmd.Dir
		c.Stdin, c.Stdout, c.Stderr = cmd.Stdin, cmd.Stdout, cmd.Stderr
		if err := c.Run(); err != nil {
			return fmt.Errorf("execute cmd failed: %v: %w", args, err)
		}
	}
	return nil
}
