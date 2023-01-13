package configs

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"infra/cros/cmd/cros_test_runner/common"
)

// GenerateHwConfigs generates hw tests execution for lab environment.
func GenerateHwConfigs(ctx context.Context) *Configs {
	mainConfigs := []*CommandExecutorPairedConfig{}
	mainConfigs = append(mainConfigs, InputValidation_NoExecutor)
	mainConfigs = append(mainConfigs, ParseEnvInfo_NoExecutor)
	mainConfigs = append(mainConfigs, InvServiceStart_InvExecutor)
	mainConfigs = append(mainConfigs, LoadDutTopology_InvExecutor)
	mainConfigs = append(mainConfigs, InvServiceStop_InvExecutor)
	mainConfigs = append(mainConfigs, CtrStartAsync_CtrExecutor)
	mainConfigs = append(mainConfigs, GcloudAuth_CtrExecutor)
	mainConfigs = append(mainConfigs, DutServerStart_CrosDutExecutor)
	mainConfigs = append(mainConfigs, ProvisionServerStart_CrosProvisionExecutor)
	mainConfigs = append(mainConfigs, ProvisionInstall_CrosProvisionExecutor)
	mainConfigs = append(mainConfigs, TestServerStart_CrosTestExecutor)
	mainConfigs = append(mainConfigs, TestsExecution_CrosTestExecutor)
	mainConfigs = append(mainConfigs, RdbPublishStart_CrosRdbPublishExecutor)
	mainConfigs = append(mainConfigs, RdbPublishUpload_CrosRdbPublishExecutor)
	// TODO (b/241155482): Enable TKO publish after tko publish issues are fixed.
	// mainConfigs = append(mainConfigs, TkoPublishStart_CrosTkoPublishExecutor)
	// mainConfigs = append(mainConfigs, TkoPublishUpload_CrosTkoPublishExecutor)
	mainConfigs = append(mainConfigs, GcsPublishStart_CrosGcsPublishExecutor)
	mainConfigs = append(mainConfigs, GcsPublishUpload_CrosGcsPublishExecutor)
	mainConfigs = append(mainConfigs, CtrStop_CtrExecutor)

	// Clean up configs. They will be executed if any failures occurs in main configs.
	// If any of the cleanup cmd is already executed, they will be skipped.
	cleanupConfigs := []*CommandExecutorPairedConfig{}
	cleanupConfigs = append(cleanupConfigs, GcsPublishStart_CrosGcsPublishExecutor)
	cleanupConfigs = append(cleanupConfigs, GcsPublishUpload_CrosGcsPublishExecutor)
	cleanupConfigs = append(cleanupConfigs, CtrStop_CtrExecutor)

	return &Configs{MainConfigs: mainConfigs, CleanupConfigs: cleanupConfigs}
}

// GetHwConfigsEnvVars gets all env vars that are required for hw test execution configs.
func GetHwConfigsEnvVars() []string {
	return []string{"LUCI_CONTEXT", "GCE_METADATA_HOST", "GCE_METADATA_IP", "GCE_METADATA_ROOT"}
}

// GetHwConfigsGcsUrl gets gcs url for hw test execution configs.
func GetHwConfigsGcsUrl() string {
	return fmt.Sprintf("%s/%s/%s", common.HwTestLabGsRoot, time.Now().Format("2006-01-02"), uuid.New().String())
}

// GetHwConfigsStainlessUrl gets stainless url.
func GetHwConfigsStainlessUrl(gcsUrl string) string {
	return fmt.Sprintf("%s%s", common.StainlessUrlPrefix, gcsUrl[len("gs://"):])
}
