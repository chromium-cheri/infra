package config

import (
	"strings"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

func TestCreateDummyProject(t *testing.T) {

	Convey("Given a project creator", t, func() {
		Convey("When using the default values", func() {
			projectConfig := CreateDummyConfig()

			So(projectConfig.Project.DisplayName, ShouldEqual, "Chromium")
			So(projectConfig.Monorail.Project, ShouldEqual, "chromium")
			So(projectConfig.Realms[0].TestVariantAnalysis.BqExports[0].Table.Dataset, ShouldEqual, "chromium")
		})

		Convey("When using a key", func() {
			chromeOsKey := "chromeos"

			projectConfig := CreateDummyConfigWithKey(chromeOsKey)

			So(projectConfig.Project.DisplayName, ShouldEqual, strings.Title(chromeOsKey))
			So(projectConfig.Monorail.Project, ShouldEqual, chromeOsKey)
			So(projectConfig.Realms[0].TestVariantAnalysis.BqExports[0].Table.Dataset, ShouldEqual, chromeOsKey)
		})
	})

}
