package analysis

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"cloud.google.com/go/pubsub"
	"golang.org/x/net/context"
	"google.golang.org/api/option"

	"go.chromium.org/gae/service/datastore"
	"go.chromium.org/gae/service/info"
	"go.chromium.org/luci/buildbucket"
	bbapi "go.chromium.org/luci/common/api/buildbucket/buildbucket/v1"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/common/retry/transient"
	"go.chromium.org/luci/server/auth"

	"infra/appengine/luci-migration/storage"

	"go.chromium.org/luci/common/clock"
)

// This file implements updating BuilderBuilds entities.

// ProcessPubSub pulls Buildbucket pubsub messages and updates/creates
// storage.BuilderBuilds entities that have an existing parent.
func ProcessPubSub(c context.Context, receiveTimeout time.Duration) error {
	origC := c
	transport, err := auth.GetRPCTransport(c, auth.AsSelf)
	if err != nil {
		return errors.Annotate(err, "could not get RPC transport").Err()
	}
	httpClient := &http.Client{Transport: transport}

	psClient, err := pubsub.NewClient(c, "cr-buildbucket", option.WithHTTPClient(httpClient))
	if err != nil {
		return err
	}

	receiveCtx, cancelReceive := clock.WithTimeout(c, receiveTimeout)

	byBuilder := map[storage.BuilderID]chan *msg{}
	var byBuilderMu sync.Mutex
	var wg sync.WaitGroup
	processMsg := func(c context.Context, data []byte) error {
		msg, builderID, err := parseMessage(c, data)
		if err != nil || msg == nil {
			return err
		}

		byBuilderMu.Lock()
		messages := byBuilder[builderID]
		if messages == nil {
			messages = make(chan *msg)
			// strictly speaking, we are adding an unbounded number of builders
			// to the map. In practice, we have < 1000 builders that we track
			// so it should fit the process memory. This will be updated if we see
			// OOMs.
			byBuilder[builderID] = messages
			wg.Add(1)

			// Do all builder-specific processing in a dedicated goroutine.
			go func() {
				defer wg.Done()

				// before we call updateBuilder, do we even care about this builder?
				switch exists, err := datastore.Exists(c, &storage.Builder{ID: builderID}); {
				case err != nil:
					// we don't know if we should process message for this builder
					cancelReceive()
					return

				case !exists.Any():
					// we don't care about this builder. Ack all messages.
					for m := range messages {
						m.done <- nil
					}

				default:
					updateBuilder(origC, builderID, messages)
				}
			}()
		}
		byBuilderMu.Unlock()

		messages <- msg
		return <-msg.done
	}

	subID := fmt.Sprintf("projects/cr-buildbucket/subscriptions/%s-analysis", info.AppID(c))
	err = psClient.Subscription(subID).Receive(receiveCtx, func(c context.Context, m *pubsub.Message) {
		var err error
		defer func() {
			switch {
			case transient.Tag.In(err):
				logging.WithError(err).Warningf(c, "nacking message")
				m.Nack() // retry
			case err != nil:
				logging.WithError(err).Errorf(c, "acking message")
				fallthrough
			default:
				m.Ack()
			}
		}()
		err = processMsg(c, m.Data)
	})

	// receiving exited, but we still have builder goroutines running.
	// Tell them to stop, wait for them and exit.
	for _, ch := range byBuilder {
		close(ch)
	}
	wg.Wait()
	return err
}

// msg is sent by ProcessPubSub to updateBuilder.
type msg struct {
	success  bool
	CL       buildbucket.GerritChange
	buildbot bool
	build    storage.Build
	done     chan error
}

func (m *msg) addTo(bs *storage.BuildSet) {
	side := &bs.LUCI
	if m.buildbot {
		side = &bs.Buildbot
	}
	if m.success {
		side.Success = true
	} else if side.Failures < 3 {
		side.Failures++
	}

	durNumerator := side.AvgRunDurationSec*float64(side.AvgRunDurationBuildCount) + m.runDuration.Seconds()
	side.AvgRunDurationSec = durNumerator / float64(side.AvgRunDurationSec+1)
	side.AvgRunDurationBuildCount++
}

// parseMessage parses msg from pubsub message data.
// Returns a nil message if it should be ignored.
func parseMessage(c context.Context, data []byte) (m *msg, id storage.BuilderID, err error) {
	var msg struct {
		Build bbapi.ApiCommonBuildMessage
	}
	if err = json.Unmarshal(data, &msg); err != nil {
		err = errors.Annotate(err, "failed to unmarshal message %q; dropping message", data).Err()
		return
	}

	var b buildbucket.Build
	if err = b.ParseMessage(&msg.Build); err != nil {
		err = errors.Annotate(err, "failed to parse build %d", msg.Build.Id).Err()
		return
	}

	if b.Status != buildbucket.StatusSuccess && b.Status != buildbucket.StatusFailure {
		// won't contribute to analysis
		return
	}
	if b.CreationTime.Before(clock.Now(c).Add(-7 * 24 * time.Hour)) {
		return // too old
	}

	// currently we supported only Gerrit CLs as a buildset
	// and only one CL.
	var cl *buildbucket.GerritChange
	for _, bs := range b.BuildSets {
		var ok bool
		if cl, ok = bs.(*buildbucket.GerritChange); ok {
			break
		}
	}
	if cl == nil {
		return
	}

	id.Builder = b.Builder
	buildbot := false
	switch {
	case strings.HasPrefix(b.Bucket, "master."):
		id.Master = strings.TrimPrefix(b.Bucket, "master.")
	case strings.HasPrefix(b.Bucket, "luci."):
		buildbot = true
		id.Master, _ = b.Input.Properties.(map[string]interface{})["mastername"].(string)
	}
	if id.Master == "" || id.Builder == "" {
		logging.Infof(c, "could not determine builder id for for build %d", b.ID)
		return
	}

	runDuration, _ := b.RunDuration()
	m = &msg{
		buildbot:    buildbot,
		CL:          *cl,
		runDuration: runDuration,
		success:     b.Status == buildbucket.StatusSuccess,
		done:        make(chan error),
	}
	return
}

type msgByCL map[string][]*msg

// updateBuilder accepts messages for the given builder, buffers them and
// updates the datastore.
//
// When a message is processed, sends the error to msg.done.
// May send a transient error, in which case the message should be retried.
//
// Stops when the message channel is closed.
func updateBuilder(c context.Context, id storage.BuilderID, messages chan *msg) {
	// we will buffer up to 10 messages for up to 1sec before updating the
	// entity.
	const bufSize = 10
	// Currently we support only Gerrit changes.
	var buf msgByCL

	stop := false
	for !stop {
		forceUpdate := false
		select {
		case m, ok := <-messages:
			if !ok {
				stop = true
				forceUpdate = true
			} else {
				if buf == nil {
					buf = make(msgByCL, bufSize)
				}
				bss := m.CL.String()
				buf[bss] = append(buf[bss], m)
			}
		case time.After(time.Second):
			forceUpdate = true
		}

		if !forceUpdate && len(buf) < bufSize {
			continue
		}

		// It is time to update the datastore.
		// While we are updating, message sending for this particular builder
		// will block.
		err := updateStoredBuildSets(c, id, buf)
		// Reply to buffered messages.
		for _, msgs := range buf {
			for _, m := range msgs {
				m.done <- err
			}
		}
		buf = nil
	}
}

// updateStoredBuildSets updates BuildSet datastore entities.
func updateStoredBuildSets(c context.Context, id storage.BuilderID, updates msgByCL) error {
	return datastore.RunInTransaction(c, func(ctx context.Context) error {
		builderKey := datastore.KeyForObj(c, &storage.Builder{ID: id})
		entities := make([]*storage.BuildSet, 0, len(updates))
		for bs := range updates {
			entities = append(entities, &storage.BuildSet{Parent: builderKey, ID: bs})
		}

		// datastore.Get(c, <slice>) is guaranteed to return nil or errors.MultiError.
		if err, _ := datastore.Get(ctx, entities).(errors.MultiError); err != nil {
			// return an error if at least of the returned errors is not nil and not DNE
			lme := errors.NewLazyMultiError(len(err))
			for i, ierr := range err {
				if ierr != datastore.ErrNoSuchEntity {
					lme.Assign(i, ierr)
				}
			}
			if err := lme.Get(); err != nil {
				return err
			}
		}

		// update existing build sets
		for _, entity := range entities {
			const max = 1000
			if len(entity.Buildbot.Builds)+len(entity.LUCI.Builds) > max {
				logging.Errorf(c, "refusing to add more than %d builds to buildset %s", max, entity.ID)
				continue
			}

			msgs := updates[entity.ID]
			for _, m := range msgs {
				side := &entity.LUCI
				if m.buildbot {
					side = &entity.Buildbot
				}
				// make sure we are not adding a dup
				dup := false
				for _, b := range side.Builds {
					if b.ID == m.build.ID {
						dup = true
						break
					}
				}
				if !dup {
					side.Builds = append(side.Builds, m.build)
				}
			}
		}

		return transient.Tag.Apply(datastore.Put(c, entities))

	}, nil)
}
