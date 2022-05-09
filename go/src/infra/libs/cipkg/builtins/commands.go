package builtins

import (
	"context"
	"fmt"
	"os/exec"

	"github.com/google/shlex"
)

// TODO: determine if we really want this or replace it with a more
// conventional solution. It's only useful when we don't want to introduce a
// shell to execute a sequence of commands.
const CommandsBuilder = BuiltinBuilderPrefix + "commands"

func commands(ctx context.Context, cmd *exec.Cmd) error {
	for _, raw := range cmd.Args[1:] {
		args, err := shlex.Split(raw)
		if err != nil {
			return fmt.Errorf("failed to parse command: %s: %w", raw, err)
		}
		c := exec.CommandContext(ctx, args[0], args[1:]...)
		c.Env = cmd.Env
		c.Dir = cmd.Dir
		c.Stdin, c.Stdout, c.Stderr = cmd.Stdin, cmd.Stdout, cmd.Stderr
		if err := c.Run(); err != nil {
			return fmt.Errorf("failed to execute cmd: %v: %w", args, err)
		}
	}
	return nil
}
