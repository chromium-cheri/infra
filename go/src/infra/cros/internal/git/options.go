package git

import "strconv"

type cloneOpt interface {
	cloneOptArgs() []string
}

type fetchOpt interface {
	fetchOptArgs() []string
}

type DepthOpt struct {
	depth int
}

func Depth(depth int) *DepthOpt {
	return &DepthOpt{depth: depth}
}

func (o DepthOpt) args() []string {
	return []string{"--depth", strconv.Itoa(o.depth)}
}

func (o DepthOpt) cloneOptArgs() []string { return o.args() }
func (o DepthOpt) fetchOptArgs() []string { return o.args() }

type NoTagsOpt struct {
	enabled bool
}

func NoTags(enabled bool) *NoTagsOpt {
	return &NoTagsOpt{enabled: enabled}
}

func (o NoTagsOpt) args() []string {
	if o.enabled {
		return []string{"--no-tags"}
	}

	return []string{}
}

func (o NoTagsOpt) cloneOptArgs() []string { return o.args() }
func (o NoTagsOpt) fetchOptArgs() []string { return o.args() }
