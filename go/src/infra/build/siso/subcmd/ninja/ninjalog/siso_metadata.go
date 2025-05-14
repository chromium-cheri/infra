package ninjalog

// Package ninjalog contains structs relevant to siso in the ninjalog.

// This package intentionally only contains structs so that it can be imported
// without pulling along siso's baggage.

// SisoMetadata contains metadata that is populated directly by siso.
type SisoMetadata struct {
	// SisoVersion is the SemVer of siso.
	SisoVersion string `json:"siso_version"`
}
