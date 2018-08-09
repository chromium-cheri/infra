package cmd

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
)

// changeEntry describes the interface for a recorded change.
type changeEntry interface {
	io.WriterTo
}

var _ changeRecorder = &changeLog{}

type changeLog struct {
	changes []changeEntry
}

func (cl *changeLog) RecordChange(changeReporter changeEntry) {
	cl.changes = append(cl.changes, changeReporter)
}

func (cl *changeLog) WriteTo(w io.Writer) (int64, error) {
	var n int64
	bw := bufio.NewWriter(w)
	for _, c := range cl.changes {
		n2, _ := c.WriteTo(w)
		n += n2
	}
	return n, bw.Flush()
}

var _ changeEntry = cipdChange{}

type cipdChange struct {
	Package string
	OldID   string
	NewID   string
}

func (c cipdChange) WriteTo(w io.Writer) (int64, error) {
	n, err := fmt.Fprintf(w, "Moved CIPD package %s prod ref from %s to %s\n",
		c.Package, c.OldID, c.NewID)
	return int64(n), err
}

var _ changeEntry = gitChange{}

type gitChange struct {
	Repo    string
	Commits []gitCommit
}

func (g gitChange) WriteTo(w io.Writer) (int64, error) {
	var b bytes.Buffer
	b.WriteString("Pushed commits to repo ")
	b.WriteString(g.Repo)
	b.WriteString(":\n")
	for _, c := range g.Commits {
		b.WriteString(c.String())
		b.WriteRune('\n')
	}
	b.WriteRune('\n')
	return b.WriteTo(w)
}

type gitCommit struct {
	Hash    string
	Summary string
}

func (c gitCommit) String() string {
	return fmt.Sprintf("%s %s", c.Hash, c.Summary)
}
