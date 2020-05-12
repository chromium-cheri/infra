package handler

import (
	"context"
	. "github.com/smartystreets/goconvey/convey"
	"go.chromium.org/luci/appengine/gaetesting"
	"testing"
)

type fakeAlertPopulator struct {
}

func (ap *fakeAlertPopulator) populateAlertsNonGrouping(c context.Context) error {
	return nil
}

func TestMigrateToUngroupedAlerts(t *testing.T) {
	Convey("test migrate to ungrouped alerts should not run if autogrouping is off", t, func() {
		c := gaetesting.TestingContext()
		ap := &fakeAlertPopulator{}
		err := migrateToUngroupedAlerts(c, false, ap)
		So(err, ShouldNotBeNil)
	})

	Convey("test migrate to ungrouped alerts", t, func() {
		c := gaetesting.TestingContext()
		ap := &fakeAlertPopulator{}
		err := migrateToUngroupedAlerts(c, true, ap)
		So(err, ShouldBeNil)
	})
}
