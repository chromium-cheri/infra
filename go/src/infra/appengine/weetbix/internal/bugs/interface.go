package bugs

import (
	"errors"
	"infra/appengine/weetbix/internal/clustering"
)

type BugToUpdate struct {
	BugName string
	// Current cluster statistics for the given bug.
	Cluster *clustering.Cluster
}

var ErrCreateSimulated = errors.New("CreateNew did not create a bug as the bug manager is in simulation mode")
