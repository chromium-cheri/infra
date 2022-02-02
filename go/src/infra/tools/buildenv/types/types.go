package types

import (
	"crypto/sha256"
	"encoding/gob"
	"fmt"
	"path/filepath"
)

type Derivation struct {
	Name     string
	Platform string

	Builder string
	Args    []string
	Env     []string

	Inputs  []string
	Outputs []string
}

func (d Derivation) ID() DerivationID {
	h := sha256.New()
	gob.NewEncoder(h).Encode(d)
	return DerivationID(fmt.Sprintf("%s-%x", d.Name, h.Sum(nil)))
}

type DerivationID string

func (id DerivationID) DataPath(storageDir string) string {
	return filepath.Join(storageDir, string(id))
}

func (id DerivationID) MetaPath(storageDir string) string {
	return filepath.Join(storageDir, string(id)+".drv")
}

// Self-contained derivations
type DerivationClosure []Derivation

type BuildStep interface {
	// Evaluate the build to generate the derivation. It will evaluate all its
	// dependencies for the inputs of Derivations.
	Evaluate(storageDir string) (DerivationClosure, error)

	// Return the evaluated derivation. Panic if it's called before evaluated.
	Derivation() Derivation
}
