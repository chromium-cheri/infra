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
		Status:          Status_ACTIVE,
		FailingBuilders: map[string]bool{step.Build.BuilderName: true},
		PassingBuilders: map[string]bool{},
		FailingBuilds:   []*messages.Build{step.Build},
	}
}

// Returns the currently active alert matching the signature, if any is
// currently active.
func (s *inMemAlertStore) ActiveAlertForSignature(sig string) *StoredAlert {
	if alert, ok := s.storedAlerts[sig]; ok && alert.Status == Status_ACTIVE {
		return alert
	}
	return nil
}

func (s *inMemAlertStore) ActiveAlertsForBuilder(builderName string) []*StoredAlert {
	ret := []*StoredAlert{}
	keys := []string{}
	for key, _ := range s.storedAlerts {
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
