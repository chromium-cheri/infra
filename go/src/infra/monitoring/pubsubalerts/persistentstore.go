package pubsubalerts

import (
	"fmt"
	//"log"

	"infra/monitoring/messages"

	"golang.org/x/net/context"

	"github.com/luci/gae/service/datastore"
)

const (
	storedAlertKind = "StoredAlert"
)

// Load is an implementation of datastore.PropertyLoadSaver that converts
// a slices of builder names to a maps of builder name to bool.
func (sa *StoredAlert) Load(m datastore.PropertyMap) error {
	fbs := m["FailingBuilder"].Slice()
	delete(m, "FailingBuidler")

	pbs := m["PassingBuilder"].Slice()
	delete(m, "PassingBuilder")

	sa.FailingBuilders = stringSet{}.fromPropertySlice(fbs)
	sa.PassingBuilders = stringSet{}.fromPropertySlice(pbs)

	err := datastore.GetPLS(sa).Load(m)
	if err != nil {
		return err
	}

	return nil
}

// Save is an implementation of datstore.PropertyLoadSaver that converts
// maps of builder names to bool to slices of builder names.
func (sa *StoredAlert) Save(withMeta bool) (datastore.PropertyMap, error) {
	props, err := datastore.GetPLS(sa).Save(withMeta)
	if err != nil {
		return nil, err
	}

	props["FailingBuilder"] = sa.FailingBuilders.toPropertySlice()
	props["PassingBuilder"] = sa.PassingBuilders.toPropertySlice()

	return props, nil
}

// PersistentAlertStore implements the AlertStore interface with in-memory storage.
// Use this only for testing or command-line utility debugging.
type PersistentAlertStore struct {
}

// NewAlertStore returns a new instance of a persitent alert store
// suitable for production use.
func NewAlertStore() *PersistentAlertStore {
	return &PersistentAlertStore{}
}

// StoreAlert stores the alert in the datastore.
func (s *PersistentAlertStore) StoreAlert(ctx context.Context, alert *StoredAlert) error {
	return datastore.Put(ctx, alert)
}

// NewAlert creates a new StoredAlert for a given BuildStep.
func (s *PersistentAlertStore) NewAlert(ctx context.Context, step *messages.BuildStep) (*StoredAlert, error) {
	sa := &StoredAlert{
		Signature:       alertSignature(step.Step),
		Status:          StatusActive,
		FailingBuilders: stringSet{step.Build.BuilderName: true},
		PassingBuilders: stringSet{},
		FailingBuilds:   []StoredBuild{storedBuild(step.Build)},
	}

	if err := datastore.AllocateIDs(ctx, sa); err != nil {
		return nil, err
	}

	err := s.StoreAlert(ctx, sa)
	if err != nil {
		return nil, err
	}

	return sa, nil
}

// ActiveAlertForSignature returns the currently active alert matching the signature,
// if any is currently active.
func (s *PersistentAlertStore) ActiveAlertForSignature(ctx context.Context, sig string) (*StoredAlert, error) {
	q := datastore.NewQuery(storedAlertKind).
		Eq("Status", StatusActive).
		Eq("Signature", sig).
		Limit(2)

	ret := []*StoredAlert{}
	err := datastore.GetAll(ctx, q, &ret)

	if len(ret) > 1 {
		return nil, fmt.Errorf("Multiple active alerts for signature %q", sig)
	} else if len(ret) > 0 {
		return ret[0], err
	}
	return nil, nil
}

// ActiveAlertsForBuilder returns any active alerts associate with the builder.
func (s *PersistentAlertStore) ActiveAlertsForBuilder(ctx context.Context, builderName string) ([]*StoredAlert, error) {

	// TODO: mastername too?
	q := datastore.NewQuery(storedAlertKind).
		Eq("Status", StatusActive).
		Eq("FailingBuilderSlice", builderName)

	ret := []*StoredAlert{}
	err := datastore.GetAll(ctx, q, &ret)

	return ret, err
}
