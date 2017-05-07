package frontend

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"net/http"
	"sort"

	"golang.org/x/net/context"

	"github.com/luci/gae/service/datastore"
	"github.com/luci/gae/service/urlfetch"
	"github.com/luci/luci-go/common/errors"
	"github.com/luci/luci-go/common/logging"
	"github.com/luci/luci-go/grpc/prpc"
	"github.com/luci/luci-go/milo/api/proto"
)

var masters = []string{
	"chromium.gatekeeper",
	"chromium.fyi",
	"chromium.memory",
	"chromium.webkit",
	"chromium.chrome",
	"chromium.chromedriver",
	"chromium.gpu.fyi",
	"chromium.lkgr",
	"chromium.swarm",
	"chromium.gpu",
	"chromium.chromiumos",
	"chromium.webrtc",
	"chromium.webrtc.fyi",
	"chromium.perf.fyi",
	"chromium.win",
	"chromium.mac",
	"chromium.linux",
	"chromium.android",
	"chromium.tools.build",
	"chromium.goma",
	"chromium.android.fyi",
	"chromium.infra",
	"chromium.infra.cron",
	"chromium.infra.codesearch",
	"chromium.perf",
	"tryserver.chromium.perf",
	"tryserver.chromium.win",
	"tryserver.chromium.mac",
	"tryserver.chromium.linux",
	"tryserver.chromium.android",
	"tryserver.chromium.angle",
}

func discoverNewBuilders(c context.Context) error {
	client := milo.NewBuildbotPRPCClient(&prpc.Client{
		Host: "luci-milo.appspot.com",
		C:    &http.Client{Transport: urlfetch.Get(c)},
	})

	var lme errors.LazyMultiError
	for i, m := range masters {
		logging.Infof(c, "%s: discovering new builders", m)
		if err := discoverNewBuildersOf(c, client, m); err != nil {
			logging.WithError(err).Errorf(c, "failed")
			lme.Assign(i, err)
		}

	}
	return lme.Get()
}

func discoverNewBuildersOf(c context.Context, buildbotClient milo.BuildbotClient, master string) error {
	builderNames, err := fetchBuilderNames(c, buildbotClient, master)
	if err != nil {
		return errors.Annotate(err).Reason("could not fetch builder names from master %(master)s").
			D("master", master).
			Err()
	}

	toFetch := make([]interface{}, len(builderNames))
	for i, b := range builderNames {
		toFetch[i] = &builder{ID: builderID(master, b)}
	}
	err = datastore.Get(c, toFetch...)
	var toPut []interface{}
	var newNames []string
	if err != nil {
		for i, e := range err.(errors.MultiError) {
			switch e {
			case nil:
				//ok

			case datastore.ErrNoSuchEntity:
				newNames = append(newNames, builderNames[i])
				toPut = append(toPut, toFetch[i])

			default:
				return err
			}
		}
	}

	if len(toPut) == 0 {
		return nil
	}

	if err := datastore.Put(c, toPut...); err != nil {
		return err
	}
	logging.Infof(c, "discovered new builders: %q", newNames)
	return nil
}

type buildbotMasterJSON struct {
	Builders map[string]struct{}
}

func fetchBuilderNames(c context.Context, buildbotClient milo.BuildbotClient, master string) ([]string, error) {
	// this is inefficient, but there is no better API
	res, err := buildbotClient.GetCompressedMasterJSON(c, &milo.MasterRequest{Name: master})
	if err != nil {
		return nil, errors.Annotate(err).Reason("GetCompressedMasterJSON RPC failed").Err()

	}
	ungzip, err := gzip.NewReader(bytes.NewReader(res.Data))
	if err != nil {
		return nil, err
	}

	var masterJSON buildbotMasterJSON
	if err := json.NewDecoder(ungzip).Decode(&masterJSON); err != nil {
		return nil, err
	}

	builders := make([]string, 0, len(masterJSON.Builders))
	for b := range masterJSON.Builders {
		builders = append(builders, b)
	}
	sort.Strings(builders)
	return builders, nil
}
