package satlab

import (
	"errors"
	"strings"
)

// ArgumentParseResult is the result of parsing arguments.
type ArgumentParseResult struct {
	PositionalArgs []string
	NullaryFlags   map[string]bool
	Flags          map[string]string
}

// CommandParseResult is similar to the result of parsing arguments, but has subcommand
// positional arguments split off from the rest.
type CommandParseResult struct {
	Command        []string
	PositionalArgs []string
	NullaryFlags   map[string]bool
	Flags          map[string]string
}

const (
	defaultArity = 2
)

const (
	nonFlag     = iota
	nullaryFlag = iota
	unaryFlag   = iota
	equalsFlag  = iota
)

// StripFlagPrefix removes a - or -- prefix from a flag.
func stripFlagPrefix(flag string) string {
	if flag == "--" {
		return flag
	}
	if strings.HasPrefix(flag, "---") {
		return flag
	}
	for i := 0; i < 2; i++ {
		flag = strings.TrimPrefix(flag, "-")
	}
	return flag
}

// LooksLikeFlag returns a boolean indicating whether the given string appears to be a flag or not.
func looksLikeFlag(flag string) bool {
	return strings.HasPrefix(flag, "-")
}

// ClassifyFlag determines what type of flag a flag is.
func classifyFlag(args []string, idx int, knownNullaryFlags map[string]bool) int {
	if knownNullaryFlags == nil {
		knownNullaryFlags = make(map[string]bool)
	}
	lastIdx := -1 + len(args)
	arg := ""
	nextArg := ""
	if idx <= lastIdx {
		arg = args[idx]
	}
	if idx+1 <= lastIdx {
		nextArg = args[idx+1]
	}
	argContent := stripFlagPrefix(arg)

	// If we're past the end, we are not a nullary flag.
	if idx > lastIdx {
		return nonFlag
	}
	// If we don't look like a flag, we are not a flag.
	if !looksLikeFlag(arg) {
		return nonFlag
	}

	// If the argument contains =, it is an equals flag such as
	// --key=value .
	if strings.Contains(arg, "=") {
		return equalsFlag
	}

	// If our flag is at the end, we are nullary by default.
	if idx == lastIdx {
		return nullaryFlag
	}
	// If the content of the flag is known to be nullary, then
	// we force the interpretation of the flag as nullary.
	if present := knownNullaryFlags[argContent]; present {
		return nullaryFlag
	}

	// If the next argument looks like a flag, assume that the
	// current flag is nullary.
	if looksLikeFlag(nextArg) {
		return nullaryFlag
	}

	// By default, we are a non-nullary flag.
	return unaryFlag
}

// ParseArguments walks the arguments given to the satlab command and determines what type each of them are.
func parseArguments(args []string, knownNullaryFlags map[string]bool) (*ArgumentParseResult, error) {
	var positionalArgs []string
	nullaryFlags := make(map[string]bool)
	flags := make(map[string]string)

	i := 0
	lastIdx := -1 + len(args)
	for {
		if i > lastIdx {
			break
		}
		arg := args[i]
		nextArg := ""
		if i+1 <= lastIdx {
			nextArg = args[i+1]
		}
		argContent := stripFlagPrefix(arg)
		classification := classifyFlag(args, i, knownNullaryFlags)
		switch classification {
		case nonFlag:
			positionalArgs = append(positionalArgs, arg)
			i += 1
		case nullaryFlag:
			nullaryFlags[argContent] = true
			i += 1
		case unaryFlag:
			flags[argContent] = nextArg
			i += 2
		case equalsFlag:
			words := strings.SplitN(arg, "=", 2)
			if len(words) < 2 {
				return nil, errors.New("equals flag unexpectedly short")
			}
			key := words[0]
			value := words[1]
			flags[stripFlagPrefix(key)] = value
			i += 1
		default:
			return nil, errors.New("unhandled argument classification")
		}
	}
	return &ArgumentParseResult{
		PositionalArgs: positionalArgs,
		NullaryFlags:   nullaryFlags,
		Flags:          flags,
	}, nil
}

// ParseCommand parses a command.
func ParseCommand(args []string, commandArity map[string]int, knownNullaryFlags map[string]bool) (*CommandParseResult, error) {
	if commandArity == nil {
		commandArity = make(map[string]int)
	}
	if knownNullaryFlags == nil {
		knownNullaryFlags = make(map[string]bool)
	}
	p, err := parseArguments(args, knownNullaryFlags)
	if err != nil {
		return nil, err
	}
	if len(p.PositionalArgs) == 0 {
		return nil, errors.New("command has no arguments")
	}
	arity, ok := commandArity[p.PositionalArgs[0]]
	// Assume that an unrecognized command has the default arity.
	if !ok {
		arity = defaultArity
	}
	if arity <= 0 {
		return nil, errors.New("arity must be positive")
	}
	if arity >= 3 {
		return nil, errors.New("large arities >=3 not supported")
	}
	if arity > len(p.PositionalArgs) {
		return nil, errors.New("arity of command is greater than number of supplied parameters")
	}

	return &CommandParseResult{
		Command:        p.PositionalArgs[:arity],
		PositionalArgs: p.PositionalArgs[arity:],
		NullaryFlags:   p.NullaryFlags,
		Flags:          p.Flags,
	}, nil
}
