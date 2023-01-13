package interfaces

// StateKeeperInterface defines the contract a state keeper will have to satisfy.
type StateKeeperInterface interface {
	// IsStateKeeper indicates if current object is a state keeper.
	IsStateKeeper()
}

// StateKeeper that can be extended by other state keepers.
type StateKeeper struct{}

func (sk *StateKeeper) IsStateKeeper() {}
