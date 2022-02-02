package builtins

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	"infra/tools/buildenv/types"
)

const BuiltinFuncPrefix = "builtin:"

func IsBuiltinFunc(builder string) bool {
	return strings.HasPrefix(builder, BuiltinFuncPrefix)
}

func Run(ctx context.Context, logf *os.File, out string, drv types.Derivation) error {
	l := log.New(logf, "", log.LstdFlags)
	switch drv.Builder {
	case FetchURLBuilder:
		return fetchURL(ctx, out, drv.Args)
	case CIPDEnsureBuilder:
		return cipdEnsure(ctx, l, out, drv.Args)
	case EmbedFilesBuilder:
		return embedFiles(ctx, out, drv.Args)
	}
	return fmt.Errorf("invalid builtin builder: %s", drv.Builder)
}
