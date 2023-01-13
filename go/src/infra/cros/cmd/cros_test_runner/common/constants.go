package common

import "time"

// All common constants used throughout the service.
const (
	LabDockerKeyFileLocation   = "/creds/service_accounts/skylab-drone.json"
	HwTestLabGsRoot            = "gs://chromeos-test-logs/test-runner/prod"
	StainlessUrlPrefix         = "https://stainless.corp.google.com/browse/"
	GcsUrlPrefix               = "https://pantheon.corp.google.com/storage/browser/"
	CtrCipdPackage             = "chromiumos/infra/cros-tool-runner/${platform}"
	GcsPublishTestArtifactsDir = "/tmp/gcs-publish-test-artifacts/"
	TKOPublishTestArtifactsDir = "/tmp/tko-publish-test-artifacts/"
	ContainerDefaultNetwork    = "host"
	HwSwarmingBotIdPrefix      = "crossk-"
	ServiceConnectionTimeout   = 5 * time.Minute
	LroSleepTime               = 5 * time.Second
)
