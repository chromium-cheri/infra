package config

import (
	"infra/libs/vmlab/api"
)

var ConfigMapping = map[string]BuildtinConfig{
	"cts-prototype": BuildtinConfig{
		ProviderId: api.ProviderId_GCLOUD,
		GcloudConfig: api.Config_GCloudBackend{
			Project:        "betty-cloud-prototype",
			Zone:           "us-west2-a",
			MachineType:    "n2-standard-4",
			InstancePrefix: "ctsprototype-",
			PublicIp:       true,
		},
	},
}
