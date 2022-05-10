package builtins

import (
	"context"
	"os/exec"
	"strings"
)

// UDFBuilder simply runs any function registered based on the name. This allows
// users to use a go function as a builder with some caution. The function
// itself is not part of the derivation, which means the derivation won't
// change if the function's behaviour changed. So the user is responsible for
// changing the derivation to represent the possible output change if the
// UserDefinedFunction changed.
const UDFBuilderPrefix = BuiltinBuilderPrefix + "udf:"

type UserDefinedFunction func(ctx context.Context, cmd *exec.Cmd) error

var udfs map[string]UserDefinedFunction = make(map[string]UserDefinedFunction)

// TODO: Probably should panic if the same name registered multiple times?
func RegisterUserDefinedFunction(name string, f UserDefinedFunction) {
	udfs[name] = f
}

func executeUserdefinedFunction(ctx context.Context, cmd *exec.Cmd) error {
	return udfs[strings.TrimPrefix(cmd.Path, UDFBuilderPrefix)](ctx, cmd)
}
