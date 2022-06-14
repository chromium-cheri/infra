package ufs

import (
	"context"
	ufsModels "infra/unifiedfleet/api/v1/models"
	ufsApi "infra/unifiedfleet/api/v1/rpc"
	"testing"

	"github.com/google/go-cmp/cmp"
	"go.chromium.org/luci/auth/client/authcli"
)

// ensures we flag any empty host name
func TestValidUFSHostname(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	_, err := NewUFSClient(ctx, "", &authcli.Flags{})

	if err == nil {
		t.Errorf("Expected an error when invalid host passed")
	}
}

// ensures we call the appropriate UFS method (getmachinelse) and pass along the req
// only compares .Name since that is the only field in the proto we actually create
func TestGetDut(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	dutName := "host1"
	fc := fakeUFSClient{}

	expectedDut := &ufsModels.MachineLSE{Name: dutName}

	actualDut, err := fc.GetDut(ctx, &ufsApi.GetMachineLSERequest{Name: dutName})

	if diff := cmp.Diff(expectedDut.Name, actualDut.Name); diff != "" {
		t.Errorf("Unexpected diff: %s", diff)
	}

	if err != nil {
		t.Errorf("Unexpected error: %s", err)
	}
}

// ensures we call the appropriate UFS method (getasset) and pass along the req
func TestGetAsset(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	dutName := "host1"
	fc := fakeUFSClient{}

	expectedAsset := &ufsModels.Asset{Name: dutName}

	actualAsset, err := fc.GetAsset(ctx, &ufsApi.GetAssetRequest{Name: dutName})

	if diff := cmp.Diff(expectedAsset.Name, actualAsset.Name); diff != "" {
		t.Errorf("Unexpected diff: %s", diff)
	}

	if err != nil {
		t.Errorf("Unexpected error: %s", err)
	}
}

type fakeUFSClient struct{}

func (f *fakeUFSClient) GetAsset(ctx context.Context, req *ufsApi.GetAssetRequest) (*ufsModels.Asset, error) {
	return &ufsModels.Asset{
		Name: req.Name,
	}, nil
}

func (f *fakeUFSClient) GetDut(ctx context.Context, req *ufsApi.GetMachineLSERequest) (*ufsModels.MachineLSE, error) {
	return &ufsModels.MachineLSE{
		Name: req.Name,
	}, nil
}
