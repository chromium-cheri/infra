package external

import (
	"go.chromium.org/luci/common/errors"
	"golang.org/x/net/context"

	"infra/unifiedfleet/app/frontend"
)

// TODO(anushruth): Refactor ExternalServerInterfaceFactory in frontend to move all the logic here.

// GetExternalServerInterface retrieves the ExternalServerInterface from context.
func GetExternalServerInterface(ctx context.Context) (*frontend.ExternalServerInterfaceFactory, error) {
	if esif := ctx.Value(frontend.ExternalServerInterfaceFactoryKey); esif != nil {
		return esif.(*frontend.ExternalServerInterfaceFactory), nil
	}
	return nil, errors.Reason("ExternalServerInterfaceFactory not initialized in context").Err()
}
