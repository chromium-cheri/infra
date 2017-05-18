package config

import (
	"golang.org/x/net/context"

	"github.com/luci/gae/service/info"
	"github.com/luci/luci-go/luci_config/common/cfgtypes"
	"github.com/luci/luci-go/luci_config/server/cfgclient"
	"github.com/luci/luci-go/luci_config/server/cfgclient/textproto"
)

// Get returns currently imported config.
func Get(c context.Context) (*Config, error) {
	var cfg Config
	return &cfg, cfgclient.Get(
		c,
		cfgclient.AsService,
		cfgtypes.ServiceConfigSet(info.AppID(c)),
		"config.cfg",
		textproto.Message(&cfg),
		nil,
	)
}
