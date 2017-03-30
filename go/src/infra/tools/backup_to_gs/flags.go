package main

import (
	"flag"
)

// Flags holds flag values for this tool
type Flags struct {
	dir                 string
	exclude             string
	bucket              string
	dest                string
	serviceAccountCreds string
	tarStderr           string
}

// NewFlags returns a new Flags structure ready to be registered with a flag.FlagSet
func NewFlags() *Flags {
	return &Flags{}
}

// Register registers the flags for this tool into the given flag.Flagset
func (f *Flags) Register(fs *flag.FlagSet) {
	fs.StringVar(&f.dir, "dir", "", "Directory to backup")
	fs.StringVar(&f.exclude, "exclude", "", "List of PATTERNs for paths to exclude from backups, delimited by ':'. Each PATTERN is a shell glob.")
	fs.StringVar(&f.bucket, "bucket", "", "Bucket where backup should be stored")
	fs.StringVar(&f.dest, "dest", "", "Name of object to create in GCS. If not provided, the name will default to <dir>.tar.bz2.")
	fs.StringVar(&f.serviceAccountCreds, "credsfile", "", "Location of credentials file for Google Cloud Storage")
	fs.StringVar(&f.tarStderr, "tarstderr", "", "If provided, the stderr from the tar command will be written to this file")
}
