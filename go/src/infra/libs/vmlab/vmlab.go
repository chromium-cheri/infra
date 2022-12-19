package vmlab

import (
	"infra/libs/vmlab/api"
	"infra/libs/vmlab/internal/instance"
)

// TODO(mingkong): investigate proper of entry point to the lib
func NewProvider(p api.Provider) (api.InstanceApi, error) {
	return instance.ProviderFactoryImpl{}.GetProvider(p)
}
