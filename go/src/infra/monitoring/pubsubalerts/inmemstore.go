package pubsubalerts

// inMemAlertStore implements the AlertStore interface with in-memory storage.
type inMemAlertStore struct {
	storedAlerts map[string]*StoredAlert
	lastID       int
}

var (
	inMemStore = &inMemAlertStore{map[string]*StoredAlert{}, 0}
)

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
		Status:          "active",
		FailingBuilders: map[string]bool{step.Build.BuilderName: true},
		OkBuilders:      map[string]bool{},
		Builds:          []*messages.Build{step.Build},
	}
}

// Returns the currently active alert matching the signature, if any is
// currently active.
func (s *inMemAlertStore) ActiveAlertForSignature(sig string) *StoredAlert {
	if alert, ok := s.storedAlerts[sig]; ok {
		return alert
	}
	return nil
}

// TODO: replace with datastore query.
func (s *inMemAlertStore) ActiveAlertsForBuilder(builderName string) []*StoredAlert {
	ret := []*StoredAlert{}
	for _, alert := range s.storedAlerts {
		if alert.FailingBuilders[builderName] {
			ret = append(ret, alert)
		}
	}
	return ret
}
