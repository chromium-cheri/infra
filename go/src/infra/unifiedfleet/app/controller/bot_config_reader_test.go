package controller

import (
	"context"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
	"go.chromium.org/luci/appengine/gaetesting"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/common/logging/gologger"

	ufspb "infra/unifiedfleet/api/v1/models"
	"infra/unifiedfleet/app/config"
	"infra/unifiedfleet/app/external"
	"infra/unifiedfleet/app/model/registration"

	"go.chromium.org/luci/gae/service/datastore"
	configpb "go.chromium.org/luci/swarming/proto/config"
)

// encTestingContext creates a testing context which mocks the logging and
// datastore services and loads a custom config,
// which will allow the loading of a dummy bot config file
func encTestingContext() context.Context {
	c := gaetesting.TestingContextWithAppID("dev~infra-unified-fleet-system")
	c = gologger.StdConfig.Use(c)
	c = logging.SetLevel(c, logging.Error)
	c = config.Use(c, &config.Config{
		OwnershipConfig: &config.OwnershipConfig{
			GitilesHost: "test_gitiles",
			Project:     "test_project",
			Branch:      "test_branch",
			EncConfig: []*config.OwnershipConfig_ENCConfigFile{
				{
					Name:       "test_name",
					RemotePath: "test_enc_git_path",
				},
			},
		},
	})
	c = external.WithTestingContext(c)
	datastore.GetTestable(c).Consistent(true)
	return c
}

// Dummy config for bots
func mockBotConfig(botRange string, pool string) *configpb.BotsCfg {
	return &configpb.BotsCfg{
		BotGroup: []*configpb.BotGroup{
			{
				BotId:      []string{botRange},
				Dimensions: []string{"pool:" + pool},
			},
		},
	}
}

// Dummy ChromeBrowserMachine
func mockChromeBrowserMachine(id, name string) *ufspb.Machine {
	return &ufspb.Machine{
		Name: id,
		Device: &ufspb.Machine_ChromeBrowserMachine{
			ChromeBrowserMachine: &ufspb.ChromeBrowserMachine{
				Description: name,
			},
		},
	}
}

func TestImportENCBotConfig(t *testing.T) {
	// Tests the functionality for importing bot configs from the config files
	t.Parallel()
	ctx := encTestingContext()
	Convey("Import ENC Bot Config", t, func() {
		Convey("happy path", func() {
			err := ImportENCBotConfig(ctx)
			So(err, ShouldBeNil)
		})
	})
}

func TestParseBotConfig(t *testing.T) {
	// Tests the functionality for parsing and stroing bot configs in Datastore
	t.Parallel()
	ctx := encTestingContext()
	Convey("Parse ENC Bot Config", t, func() {
		Convey("happy path", func() {
			resp, err := registration.CreateMachine(ctx, mockChromeBrowserMachine("test1-1", "test1"))
			So(resp, ShouldNotBeNil)
			So(err, ShouldBeNil)

			ParseBotConfig(ctx, mockBotConfig("test{1,2}-1", "abc"), "testSwarming")

			resp, err = registration.GetMachine(ctx, "test1-1")
			So(resp, ShouldNotBeNil)
			So(err, ShouldBeNil)
			So(resp.Ownership, ShouldNotBeNil)
			So(resp.Ownership.PoolName, ShouldEqual, "abc")
			So(resp.Ownership.SwarmingInstance, ShouldEqual, "testSwarming")
		})
		Convey("Does not update non existent bots", func() {
			ParseBotConfig(ctx, mockBotConfig("test{2,3}-1", "abc"), "testSwarming")

			resp, err := registration.GetMachine(ctx, "test2-1")
			So(resp, ShouldBeNil)
			So(err, ShouldNotBeNil)
			So(err.Error(), ShouldContainSubstring, "NotFound")
		})
	})
}

func TestParseBotIds(t *testing.T) {
	// Tests the functionality for parsing botId strings
	t.Parallel()
	Convey("Parse ENC Bot Config", t, func() {
		Convey("Parse comma separated and ranges", func() {
			ids := parseBotIds("mac{9,10..15,18,19}-483")
			So(len(ids), ShouldEqual, 9)
		})
		Convey("Parse multiple ranges", func() {
			ids := parseBotIds("mac{9,10..15,18..20}-483")
			So(len(ids), ShouldEqual, 10)
		})
		Convey("Parse invalid range - ignores invalid range", func() {
			ids := parseBotIds("mac{9,10..15,22..20}-483")
			So(len(ids), ShouldEqual, 7)
		})
		Convey("Parse mal formed range - ignores malformed range", func() {
			ids := parseBotIds("mac{9,10..15,..20}-483")
			So(len(ids), ShouldEqual, 7)
		})
		Convey("Parse non digit characters in range - ignores", func() {
			ids := parseBotIds("mac{9,10,11..a}-483")
			So(len(ids), ShouldEqual, 2)
		})
	})
}
