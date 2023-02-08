package config

import (
	"infra/libs/vmlab/api"
)

type BuildtinConfig struct {
	ProviderId api.ProviderId
	// TODO(fqj): replace to a differnet type outside of api.
	GcloudConfig api.Config_GCloudBackend
}
