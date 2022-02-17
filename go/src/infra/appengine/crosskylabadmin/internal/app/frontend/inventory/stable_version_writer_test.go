package inventory

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	fleet "infra/appengine/crosskylabadmin/api/fleet/v1"
	"infra/appengine/crosskylabadmin/internal/app/frontend/internal/datastore/stableversion/satlab"
)

// TestSetSatlabStableVersion tests that SetSatlabStableVersion returns a not-yet-implemented response.
func TestSetSatlabStableVersion(t *testing.T) {
	t.Parallel()
	ctx := testingContext()
	ctx = withSplitInventory(ctx)
	tf, validate := newTestFixtureWithContext(ctx, t)
	defer validate()

	_, err := tf.Inventory.SetSatlabStableVersion(ctx, &fleet.SetSatlabStableVersionRequest{
		Strategy: &fleet.SetSatlabStableVersionRequest_SatlabHostnameStrategy{
			SatlabHostnameStrategy: &fleet.SatlabHostnameStrategy{
				Hostname: "satlab-host1",
			},
		},
		CrosVersion: "the-os",
	})
	if err != nil {
		t.Errorf("unexpected error when inserting record: %s", err)
	}

	entry, err := satlab.GetSatlabStableVersionEntryByRawID(ctx, "satlab-host1")
	if err != nil {
		t.Errorf("unexpected error during record retrieval: %s", err)
	}

	expected := &satlab.SatlabStableVersionEntry{
		ID:        "satlab-host1",
		OS:        "the-os",
		Base64Req: "GgZ0aGUtb3MSDhIMc2F0bGFiLWhvc3Qx",
	}
	actual := entry
	if diff := cmp.Diff(expected, actual, cmpopts.IgnoreUnexported(satlab.SatlabStableVersionEntry{})); diff != "" {
		t.Errorf("unexpected diff (-want +got): %s", diff)
	}
}

// TestDeleteSatlabStableVersion tests that SetSatlabStableVersion returns a not-yet-implemented response.
func TestDeleteSatlabStableVersion(t *testing.T) {
	t.Parallel()
	ctx := testingContext()
	ctx = withSplitInventory(ctx)
	tf, validate := newTestFixtureWithContext(ctx, t)
	defer validate()

	expected := "rpc error: code = Unimplemented desc = DeleteSatlabStableVersion not yet implemented"
	_, err := tf.Inventory.DeleteSatlabStableVersion(ctx, &fleet.DeleteSatlabStableVersionRequest{
		Strategy: &fleet.DeleteSatlabStableVersionRequest_SatlabHostnameDeletionCriterion{
			SatlabHostnameDeletionCriterion: &fleet.SatlabHostnameDeletionCriterion{
				Hostname: "satlab-host1",
			},
		},
	})

	actual := ""
	if err != nil {
		actual = err.Error()
	}

	if diff := cmp.Diff(expected, actual); diff != "" {
		t.Errorf("unexpected diff (-want +got): %s", diff)
	}
}
