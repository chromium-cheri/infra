package dumper

import (
	"context"

	"go.chromium.org/infra/unifiedfleet/app/controller"
)

func flushMachineLSEsWithoutRealm(ctx context.Context) (err error) {
	return controller.DeleteMachineLSEsWithoutRealm(ctx)
}
