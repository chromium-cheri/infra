package main

import (
	"flag"
)

// Flags holds flag values for this tool
type Flags struct {
	dir    string
	bucket string
	dest   string
}

// NewFlags returns a new Flags structure ready to be registered with a flag.FlagSet
func NewFlags() *Flags {
	return &Flags{}
}

// Register registers the flags for this tool into the given flag.Flagset
func (f *Flags) Register(fs *flag.FlagSet) {
	fs.StringVar(&f.dir, "dir", "", "Directory to backup")
	fs.StringVar(&f.bucket, "bucket", "", "Bucket where backup should be stored")
	fs.StringVar(&f.dest, "dest", "",
		"Name of object to create in GCS ('.tar.bz2' will be appended "+
			"automatically if absent). Defaults to value of <dir> flag.")
}
