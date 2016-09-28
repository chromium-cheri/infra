package pubsubalerts

import (
	"fmt"
	"infra/monitoring/messages"
	"sort"
)

// inMemAlertStore implements the AlertStore interface with in-memory storage.
// Use this only for testing or command-line utility debugging.
type inMemAlertStore struct {
	storedAlerts map[string]*StoredAlert
	lastID       int
}

// NewInMemAlertStore returns a new instance of an in-memory alert store
// suitable for unit tests or command line utilities.
func NewInMemAlertStore() *inMemAlertStore {
	return &inMemAlertStore{map[string]*StoredAlert{}, 0}
}

func (s *inMemAlertStore) StoreAlert(sig string, alert *StoredAlert) {
	s.storedAlerts[sig] = alert
}

func (s *inMemAlertStore) newID() string {
	ret := fmt.Sprintf("%d", s.lastID)
	s.lastID++
	return ret
}

// Creates a new StoredAlert for a given BuildStep.
func (s *inMemAlertStore) NewAlert(step *messages.BuildStep) *StoredAlert {
	return &StoredAlert{
		Key:             s.newID(),
		Signature:       alertSignature(step.Step),
		Status:          StatusActive,
		FailingBuilders: map[string]bool{step.Build.BuilderName: true},
		PassingBuilders: map[string]bool{},
		FailingBuilds:   []*messages.Build{step.Build},
	}
}

// Returns the currently active alert matching the signature, if any is
// currently active.
func (s *inMemAlertStore) ActiveAlertForSignature(sig string) *StoredAlert {
	if alert, ok := s.storedAlerts[sig]; ok && alert.Status == StatusActive {
		return alert
	}
	return nil
}

func (s *inMemAlertStore) ActiveAlertsForBuilder(builderName string) []*StoredAlert {
	ret := []*StoredAlert{}
	keys := []string{}
	for key := range s.storedAlerts {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		alert := s.storedAlerts[key]
		if alert.FailingBuilders[builderName] {
			ret = append(ret, alert)
		}
	}
	return ret
}
