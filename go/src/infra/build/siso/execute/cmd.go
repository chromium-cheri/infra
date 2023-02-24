// Package execute runs commands.
package execute

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"

	"infra/build/siso/hashfs"
	"infra/build/siso/o11y/clog"
	"infra/build/siso/reapi/digest"
	"infra/build/siso/reapi/merkletree"
	"infra/build/siso/toolsupport/shutil"

	rpb "github.com/bazelbuild/remote-apis/build/bazel/remote/execution/v2"
	log "github.com/golang/glog"
	"google.golang.org/protobuf/types/known/durationpb"
)

// Cmd represents a command being prepared or run.
type Cmd struct {
	// ID is a unique id of the cmd.
	ID string

	// Desc is a description of the cmd.
	Desc string

	// ActionName is a action name of the cmd.
	ActionName string

	// Args holds command line arguments.
	Args []string

	// Env specifies the environment of the process.
	Env []string

	// RSPFile is a filename of rsp file for the cmd.
	RSPFile string
	// RSPFileContent is a content of rsp file for the cmd.
	RSPFileContent []byte

	// CmdHash is a hash of the command line.
	CmdHash []byte

	// ExecRoot is a exec root directory of the cmd.
	ExecRoot string

	// Dir specifies the working direcotry of the cmd,
	// relative to ExecRoot.
	Dir string

	// Inputs are input files of the cmd,
	// relative to ExecRoot.
	Inputs []string // may be overridden by deps inputs.

	// ToolInputs are tool input files of the cmd,
	// relative to ExecRoot.
	ToolInputs []string // added to deps inputs.

	// Outputs are output files of the cmd,
	// relative to ExecRoot.
	Outputs []string

	// If UseSystemInputs is true, inputs may include system includes,
	// but it won't be included in remote exec request and expect such
	// files exist in platform container image.
	UseSystemInput bool

	// Deps specifies deps type of the cmd, "gcc", "msvc".
	Deps string
	// Depfile specifies a filename for dep info, relative to ExecRoot.
	Depfile string
	// DepsArgs are args to get deps.
	// if empty, it will be generated from Args + Deps.
	DepsArgs []string

	// If Restat is true
	// - output files may be used only for inputs
	// - no need to update mtime if content is not changed.
	Restat bool

	// Pure indicates the cmd is pure command, analogue to pure function.
	// i.e. inputs/outputs is fully specified, and
	// won't access other files during execution.
	// It implies it could be safely cacheable, and remote executable.
	Pure bool

	// HashFS is a hash fs that the cmd runs on.
	HashFS *hashfs.HashFS

	// Platform is a platform properties for remote execution.
	Platform map[string]string

	// RemoteWrapper is a wrapper command when the cmd runs on remote execution backend.
	RemoteWrapper string

	// RemoteCommand is a argv[0] when the cmd runs on remote execution backend, if not empty.
	// e.g. "python3".
	RemoteCommand string

	// RemoteInputs specifies substitute files for remote execution.
	// key is filename used in remote exec inputs.
	// value is filename on local disk.
	// relative to ExecRoot.
	RemoteInputs map[string]string

	// CanonicalizeDir specifies remote execution will canonicalize
	// working directory or not.
	CanonicalizeDir bool

	// DoNotCache specifies it won't update cache in remote execution.
	DoNotCache bool

	// SkipCacheLookup specifies it won't lookup cache in remote execution.
	SkipCacheLookup bool

	// Timeout specifies timeout of the cmd.
	Timeout time.Duration

	// ActionSalt is arbitrary bytes used for cache salt.
	ActionSalt []byte

	// FileTrace is a FileTrace info if enabled.
	FileTrace *FileTrace

	stdoutWriter, stderrWriter io.Writer
	stdoutBuffer, stderrBuffer bytes.Buffer

	actionDigest digest.Digest
	actionResult *rpb.ActionResult
}

// FileTrace is a file trace of the cmd.
// Path is relative to ExecRoot of the cmd.
type FileTrace struct {
	Inputs  []string
	Outputs []string
}

// Executor is an interface to run the cmd.
type Executor interface {
	Run(ctx context.Context, cmd *Cmd) error
}

// String returns an id of the cmd.
func (c *Cmd) String() string {
	return c.ID
}

// Command returns a command line string.
func (c *Cmd) Command() string {
	if len(c.Args) == 3 && c.Args[0] == "/bin/sh" && c.Args[1] == "-c" {
		return c.Args[2]
	}
	return shutil.Join(c.Args)
}

// AllInputs returns all inputs of the cmd.
func (c *Cmd) AllInputs() []string {
	if c.RSPFile == "" {
		return c.Inputs
	}
	inputs := make([]string, len(c.Inputs)+1)
	copy(inputs, c.Inputs)
	inputs[len(inputs)-1] = c.RSPFile
	return inputs
}

// AllOutputs returns all outputs of the cmd.
func (c *Cmd) AllOutputs() []string {
	if c.Depfile == "" {
		return c.Outputs
	}
	outputs := make([]string, len(c.Outputs)+1)
	copy(outputs, c.Outputs)
	outputs[len(outputs)-1] = c.Depfile
	return outputs
}

// SetStdoutWriter sets w for stdout.
func (c *Cmd) SetStdoutWriter(w io.Writer) {
	c.stdoutWriter = w
}

// SetStderrWriter sets w for stderr.
func (c *Cmd) SetStderrWriter(w io.Writer) {
	c.stderrWriter = w
}

// StdoutWriter returns a writer set for stdout.
func (c *Cmd) StdoutWriter() io.Writer {
	c.stdoutBuffer.Reset()
	if c.stdoutWriter == nil {
		return &c.stdoutBuffer
	}
	return io.MultiWriter(c.stdoutWriter, &c.stdoutBuffer)
}

// StderrWriter returns a writer set for stderr.
func (c *Cmd) StderrWriter() io.Writer {
	c.stderrBuffer.Reset()
	if c.stderrWriter == nil {
		return &c.stderrBuffer
	}
	return io.MultiWriter(c.stderrWriter, &c.stderrBuffer)
}

// Stdout returns stdout output of the cmd.
func (c *Cmd) Stdout() []byte {
	return c.stdoutBuffer.Bytes()
}

// Stderr returns stderr output of the cmd.
// XXX: remote-apis merges stderr into stdout.
func (c *Cmd) Stderr() []byte {
	return c.stderrBuffer.Bytes()
}

// ActionDigest returns action digest of the cmd.
func (c *Cmd) ActionDigest() digest.Digest {
	return c.actionDigest
}

// Digest computes action digest of the cmd.
// If ds is nil, then it will reuse the previous calculated digest if any.
func (c *Cmd) Digest(ctx context.Context, ds *digest.Store) (digest.Digest, error) {
	if !c.Pure {
		return digest.Digest{}, fmt.Errorf("unable to create digest for impure cmd %s", c.ID)
	}
	if c.HashFS == nil {
		return digest.Digest{}, fmt.Errorf("unable to get input root for %s: missing HashFS", c)
	}
	if ds == nil {
		if !c.actionDigest.IsZero() {
			return c.actionDigest, nil
		}
	}
	inputs := c.AllInputs()
	if c.UseSystemInput {
		var newInputs []string
		for _, input := range inputs {
			if strings.HasPrefix(input, "../") {
				continue
			}
			newInputs = append(newInputs, input)
		}
		clog.Infof(ctx, "drop %d system inputs -> %d", len(inputs)-len(newInputs), len(newInputs))
		inputs = newInputs
	}
	entries, err := inputTree(ctx, c.HashFS, c.ExecRoot, inputs)
	if err != nil {
		return digest.Digest{}, fmt.Errorf("failed to get input tree for %s: %w", c, err)
	}
	if len(c.RemoteInputs) > 0 {
		entries, err = remoteInputTree(ctx, c.HashFS, c.ExecRoot, c.RemoteInputs, entries)
		if err != nil {
			return digest.Digest{}, fmt.Errorf("failed to get remote input tree for %s: %w", c, err)
		}
	}
	dir := c.Dir
	if c.CanonicalizeDir {
		dir = canonicalDir(c.Dir)
		entries = canonicalizeEntries(ctx, entries, c.Dir, dir)
	}
	inputRootDigest, err := inputTreeDigest(ctx, entries, ds)
	if err != nil {
		return digest.Digest{}, fmt.Errorf("failed to get input root for %s: %w", c, err)
	}
	clog.Infof(ctx, "inputRoot: %s digests=%d", inputRootDigest, ds.Size())
	platform := platformProperty(c.Platform)
	commandDigest, err := buildCommand(ctx, c, dir, platform, ds)
	if err != nil {
		return digest.Digest{}, fmt.Errorf("failed to build command for %s: %w", c, err)
	}
	clog.Infof(ctx, "command: %s", commandDigest)

	var timeout *durationpb.Duration
	if c.Timeout > 0 {
		timeout = durationpb.New(c.Timeout)
	}

	actionDigest, err := buildAction(ctx, &rpb.Action{
		CommandDigest:   commandDigest.Proto(),
		InputRootDigest: inputRootDigest.Proto(),
		Timeout:         timeout,
		DoNotCache:      c.DoNotCache,
		Salt:            c.ActionSalt,
		Platform:        platform,
	}, ds)
	if err != nil {
		return digest.Digest{}, fmt.Errorf("failed to build action for %s: %w", c, err)
	}
	clog.Infof(ctx, "action: %s", actionDigest)
	c.actionDigest = actionDigest
	return actionDigest, nil
}

func inputTree(ctx context.Context, hashFS *hashfs.HashFS, root string, inputs []string) ([]merkletree.Entry, error) {
	if log.V(1) {
		clog.Infof(ctx, "tree @%s %s", root, inputs)
	}
	return hashFS.Entries(ctx, root, inputs)
}

func remoteInputTree(ctx context.Context, hashFS *hashfs.HashFS, root string, remoteInputs map[string]string, entries []merkletree.Entry) ([]merkletree.Entry, error) {
	if log.V(1) {
		clog.Infof(ctx, "remote tree @%s %s", root, remoteInputs)
	}
	var inputs []string
	m := map[string][]string{}
	for k, v := range remoteInputs {
		inputs = append(inputs, v)
		m[v] = append(m[v], k)
	}
	sort.Strings(inputs)
	rents, err := hashFS.Entries(ctx, root, inputs)
	if err != nil {
		return nil, err
	}
	emap := map[string]merkletree.Entry{}
	for _, e := range rents {
		for _, name := range m[e.Name] {
			e.Name = name
			emap[name] = e
		}
	}
	for i, e := range entries {
		re, ok := emap[e.Name]
		if ok {
			entries[i] = re
			delete(emap, e.Name)
		}
	}
	for _, re := range emap {
		entries = append(entries, re)
	}
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Name < entries[j].Name
	})
	return entries, nil
}

func inputTreeDigest(ctx context.Context, entries []merkletree.Entry, ds *digest.Store) (digest.Digest, error) {
	inputTree := merkletree.New(ds)
	for _, ent := range entries {
		if log.V(2) {
			clog.Infof(ctx, "input entry: %#v", ent)
		}
		err := inputTree.Set(ent)
		if err != nil {
			return digest.Digest{}, err
		}
	}

	d, err := inputTree.Build(ctx)
	if err != nil {
		return digest.Digest{}, err
	}
	return d, nil
}

func canonicalDir(dir string) string {
	if dir == "" || dir == "." {
		return ""
	}
	n := len(strings.Split(filepath.ToSlash(dir), "/"))
	elems := []string{"out"}
	for i := 1; i < n; i++ {
		elems = append(elems, "x")
	}
	return filepath.Join(elems...)
}

func fixDir(fname, dir, cdir string) string {
	if dir == cdir {
		return fname
	}
	if fname == dir {
		return cdir
	}
	for _, prefix := range []string{dir + "/", dir + `\`} {
		if strings.HasPrefix(fname, prefix) {
			return filepath.Join(cdir, strings.TrimPrefix(fname, prefix))
		}
	}
	return fname
}

func canonicalizeEntries(ctx context.Context, entries []merkletree.Entry, dir, cdir string) []merkletree.Entry {
	if cdir == "" {
		return entries
	}
	if log.V(1) {
		clog.Infof(ctx, "canonicalize dir: %s -> %s", dir, cdir)
	}
	for i := range entries {
		e := &entries[i]
		e.Name = fixDir(e.Name, dir, cdir)
	}
	return entries
}

func platformProperty(p map[string]string) *rpb.Platform {
	platform := &rpb.Platform{}
	for k, v := range p {
		platform.Properties = append(platform.Properties, &rpb.Platform_Property{
			Name:  k,
			Value: v,
		})
	}
	sort.Slice(platform.Properties, func(i, j int) bool {
		return platform.Properties[i].Name < platform.Properties[j].Name
	})
	return platform
}

func buildCommand(ctx context.Context, cmd *Cmd, dir string, platform *rpb.Platform, ds *digest.Store) (digest.Digest, error) {
	outputs := cmd.AllOutputs()
	var outs []string
	for _, out := range outputs {
		rout, err := filepath.Rel(cmd.Dir, out)
		if err != nil {
			clog.Warningf(ctx, "failed to get rel %s,%s: %v", cmd.Dir, out, err)
			rout = out
		}
		outs = append(outs, filepath.ToSlash(rout))
	}
	outputs = outs
	if len(cmd.Args) == 0 {
		return digest.Digest{}, errors.New("0 args")
	}
	args := cmd.Args
	if runtime.GOOS == "windows" && cmd.Platform["OSFamily"] != "Windows" {
		args[0] = filepath.ToSlash(args[0])
	}
	if cmd.RemoteCommand != "" {
		// don't modify cmd.Args for fallback case
		args = append([]string{cmd.RemoteCommand}, args[1:]...)
	}
	if cmd.RemoteWrapper != "" {
		args = append([]string{cmd.RemoteWrapper}, args...)
	}
	command := &rpb.Command{
		Arguments:        args,
		WorkingDirectory: dir,
		OutputFiles:      outputs,
		// use OutputPaths?
		Platform: platform, // deprecated?
	}
	for _, env := range cmd.Env {
		k, v, ok := strings.Cut(env, "=")
		if !ok {
			continue
		}
		command.EnvironmentVariables = append(command.EnvironmentVariables, &rpb.Command_EnvironmentVariable{
			Name:  k,
			Value: v,
		})
	}
	sort.Slice(command.EnvironmentVariables, func(i, j int) bool {
		return command.EnvironmentVariables[i].Name < command.EnvironmentVariables[j].Name
	})
	data, err := digest.FromProtoMessage(command)
	if err != nil {
		return digest.Digest{}, err
	}
	if ds != nil {
		ds.Set(data)
	}
	return data.Digest(), nil
}

func buildAction(ctx context.Context, action *rpb.Action, ds *digest.Store) (digest.Digest, error) {
	data, err := digest.FromProtoMessage(action)
	if err != nil {
		return digest.Digest{}, err
	}
	if ds != nil {
		ds.Set(data)
	}
	return data.Digest(), nil
}

// SetActionResults sets action result to the cmd.
func (c *Cmd) SetActionResult(result *rpb.ActionResult) {
	c.actionResult = result
}

// ActionResult returns the action result of the cmd.
func (c *Cmd) ActionResult() *rpb.ActionResult {
	return c.actionResult
}

// ExitError is an error of cmd exit.
type ExitError struct {
	ExitCode int
}

func (e ExitError) Error() string {
	return fmt.Sprintf("exit=%d", e.ExitCode)
}

// ResultFromEntries updates result from entries.
func ResultFromEntries(result *rpb.ActionResult, entries []merkletree.Entry) {
	for _, ent := range entries {
		switch {
		case !ent.Data.IsZero():
			result.OutputFiles = append(result.OutputFiles, &rpb.OutputFile{
				Path:         ent.Name,
				Digest:       ent.Data.Digest().Proto(),
				IsExecutable: ent.IsExecutable,
			})
		case ent.Target != "":
			result.OutputSymlinks = append(result.OutputSymlinks, &rpb.OutputSymlink{
				Path:   ent.Name,
				Target: ent.Target,
			})
		default:
			result.OutputDirectories = append(result.OutputDirectories, &rpb.OutputDirectory{
				Path:       ent.Name,
				TreeDigest: digest.Empty.Proto(), // XXX?
			})
		}
	}
}

// EntriesFromResult returns output file entries for the cmd and result.
func (c *Cmd) EntriesFromResult(ctx context.Context, ds hashfs.DataSource, result *rpb.ActionResult) []merkletree.Entry {
	var entries []merkletree.Entry
	for _, f := range result.GetOutputFiles() {
		if f.Digest == nil {
			continue
		}
		fname := filepath.Join(c.Dir, f.Path)
		entries = append(entries, merkletree.Entry{
			Name:         fname,
			Data:         ds.DigestData(digest.FromProto(f.Digest), fname),
			IsExecutable: f.IsExecutable,
		})
	}
	for _, s := range result.GetOutputSymlinks() {
		if s.Target == "" {
			continue
		}
		fname := filepath.Join(c.Dir, s.Path)
		entries = append(entries, merkletree.Entry{
			Name:   fname,
			Target: s.Target,
		})
	}
	for _, d := range result.GetOutputDirectories() {
		// XXX: assume execute/remoteexec processResult expands to files
		dname := filepath.Join(c.Dir, d.Path)
		entries = append(entries, merkletree.Entry{
			Name: dname,
		})
	}
	return entries
}
