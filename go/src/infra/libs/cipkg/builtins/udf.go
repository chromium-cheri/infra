package builtins

import (
	"context"
	"os/exec"
	"strings"
)

const UDFBuilderPrefix = BuiltinBuilderPrefix + "udf:"

type UserDefinedFunction func(ctx context.Context, cmd *exec.Cmd) error

var udfs map[string]UserDefinedFunction = make(map[string]UserDefinedFunction)

func RegisterUserDefinedFunction(name string, f UserDefinedFunction) {
	udfs[name] = f
}

func executeUserdefinedFunction(ctx context.Context, cmd *exec.Cmd) error {
	return udfs[strings.TrimPrefix(cmd.Path, UDFBuilderPrefix)](ctx, cmd)
}
