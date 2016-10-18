package pubsubalerts

import (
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
	err := datastore.GetPLS(sa).Load(m)
	if err != nil {
		return err
	}
	sa.FailingBuilders = map[string]bool{}
	sa.PassingBuilders = map[string]bool{}

	sa.FailingBuilders.fromSlice(sa.FailingBuilderSlice)
	sa.PassingBuilders.fromSlice(sa.PassingBuilderSlice)

	return nil
}

// Save is an implementation of datstore.PropertyLoadSaver that converts
// maps of builder names to bool to slices of builder names.
func (sa *StoredAlert) Save(withMeta bool) (datastore.PropertyMap, error) {
	sa.FailingBuilderSlice = sa.FailingBuilders.toSlice()
	sa.PassingBuilderSlice = sa.PassingBuilders.toSlice()

	props, err := datastore.GetPLS(sa).Save(withMeta)
	if err != nil {
		return nil, err
	}

	return props, nil
}

// PersistentAlertStore implements the AlertStore interface with in-memory storage.
// Use this only for testing or command-line utility debugging.
type PersistentAlertStore struct {
	// Namespace is for multitenancy.
	Namespace string
}

// NewAlertStore returns a new instance of a persitent alert store
// suitable for production use.
func NewAlertStore(namespace string) *PersistentAlertStore {
	return &PersistentAlertStore{namespace}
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
		FailingBuilders: map[string]bool{step.Build.BuilderName: true},
		PassingBuilders: map[string]bool{},
		FailingBuilds:   []StoredBuild{storedBuild(step.Build)},
	}

	if err := datastore.AllocateIDs(ctx, sa); err != nil {
		return nil, err
	}

	// Somehow getting called twice when NewAlert is called once.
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
		Eq("Signature", sig)

	var ret *StoredAlert
	err := datastore.Run(ctx, q, func(sa *StoredAlert, getCursor datastore.CursorCB) error {
		ret = sa
		return nil
	})

	return ret, err
}

// ActiveAlertsForBuilder returns any active alerts associate with the builder.
func (s *PersistentAlertStore) ActiveAlertsForBuilder(ctx context.Context, builderName string) ([]*StoredAlert, error) {

	// TODO: mastername too?
	q := datastore.NewQuery(storedAlertKind).
		Eq("Status", StatusActive).
		Eq("FailingBuilderSlice", builderName)

	_, err := q.Finalize()

	if err != nil {
		return nil, err
	}

	ret := []*StoredAlert{}
	err = datastore.GetAll(ctx, q, &ret)

	return ret, err
}
