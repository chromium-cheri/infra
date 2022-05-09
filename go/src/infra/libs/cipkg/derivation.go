package cipkg

import (
	"crypto/sha256"
	"encoding/gob"
	"fmt"
)

// Derivation is the atomic level of a build step. It should contain all
// information used during the execution in its definition. Because Derivation
// is use its content to determine if the output will be different, it should
// maintain best-effort reproducibility to keep result consistent.
type Derivation struct {
	Name     string   // The name of this derivation
	Platform string   // The platform where this derivation will be executed
	Builder  string   // The command of the execution
	Args     []string // Arguments passed to the builder
	Env      []string // Environments for the execution
	Inputs   []string // All inputted derivations used by this derivation
}

func (d Derivation) ID() string {
	h := sha256.New()
	gob.NewEncoder(h).Encode(d)
	return fmt.Sprintf("%s-%x", d.Name, h.Sum(nil))
}
