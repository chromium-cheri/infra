package inventory

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"go.chromium.org/luci/gae/service/datastore"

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

	_, sErr := tf.Inventory.SetSatlabStableVersion(ctx, &fleet.SetSatlabStableVersionRequest{
		Strategy: &fleet.SetSatlabStableVersionRequest_SatlabHostnameStrategy{
			SatlabHostnameStrategy: &fleet.SatlabHostnameStrategy{
				Hostname: "satlab-host1",
			},
		},
		CrosVersion: "the-os",
	})
	if sErr != nil {
		t.Errorf("unexpected error when inserting record: %s", sErr)
	}

	_, gErr := satlab.GetSatlabStableVersionEntryByRawID(ctx, "satlab-host1")
	if gErr != nil {
		t.Errorf("unexpected error retrieving after insertion: %s", gErr)
	}

	_, dErr := tf.Inventory.DeleteSatlabStableVersion(ctx, &fleet.DeleteSatlabStableVersionRequest{
		Strategy: &fleet.DeleteSatlabStableVersionRequest_SatlabHostnameDeletionCriterion{
			SatlabHostnameDeletionCriterion: &fleet.SatlabHostnameDeletionCriterion{
				Hostname: "satlab-host1",
			},
		},
	})
	if dErr != nil {
		t.Errorf("unexpected error deleting record that is present: %s", dErr)
	}

	_, err := satlab.GetSatlabStableVersionEntryByRawID(ctx, "satlab-host1")
	if err == nil {
		t.Errorf("getting record after deletion should have failed")
	}
	if !datastore.IsErrNoSuchEntity(err) {
		t.Errorf("unexpected error: %s", err)
	}
}
