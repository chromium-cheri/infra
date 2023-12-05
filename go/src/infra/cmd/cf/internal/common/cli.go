package common

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
)

// CLIPrinter handles all command line output.
type CLIPrinter struct {
	json bool
}

// Register parses the -json flag.
func (p *CLIPrinter) Register(fl *flag.FlagSet) {
	fl.BoolVar(&p.json, "json", false, "Format output as JSON.")
}

func (p *CLIPrinter) WriteJSONStdout(output interface{}) error {
	if p.json {
		b, err := json.MarshalIndent(output, "", "\t")
		if err != nil {
			return err
		}
		fmt.Println(string(b))
	}
	return nil
}

// WriteTextStdout writes the given human-readable output string (followed by
// a line break) to Stdout, as long as the CLI command was NOT passed the -json
// flag. If -json WAS passed, the function does nothing.
func (p *CLIPrinter) WriteTextStdout(output string, outputArgs ...interface{}) {
	if p.json {
		return
	}
	fmt.Fprintf(os.Stdout, output+"\n", outputArgs...)
}

// WriteTextStderr writes the given human-readable output string (followed by
// a line break) to Stderr, as long as the CLI command was NOT passed the -json
// flag. If -json WAS passed, the function does nothing.
func (p *CLIPrinter) WriteTextStderr(output string, outputArgs ...interface{}) {
	if p.json {
		return
	}
	fmt.Fprintf(os.Stderr, output+"\n", outputArgs...)
}
