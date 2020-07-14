package common

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
)

const gitCommitPositionFooterName = "Cr-Commit-Position"
const svnCommitPositionFooterName = "git-svn-id"

var footerFormat = regexp.MustCompile(`(?m)^([a-zA-Z0-9-_]+)\s*:\s*(.*)$`)
var gitCommitPositionFormat = regexp.MustCompile(`(.*)@{#(\d+)}`)
var svnCommitPositionFormat = regexp.MustCompile(`(.*)@(\d+)`)

var errNoPositionFooter = errors.New("No position footer found")

// GitCommit holds information about single Git commit.
type GitCommit struct {
	Host          string
	Repository    string
	Sha1          string
	CommitMessage string

	footers map[string][]string
}

// ID uniquely identifies commit.
func (c *GitCommit) ID() string {
	return fmt.Sprintf("%s-%s-%s", c.Host, c.Repository, c.Sha1)
}

// GetFooters parses git commit message and extracts desired footers. A footer
// must contain key and value separated by a colon.
func (c *GitCommit) GetFooters(name string) []string {
	if c.footers != nil {
		return c.footers[name]
	}
	c.footers = make(map[string][]string)
	results := footerFormat.FindAllStringSubmatch(c.CommitMessage, -1)
	for _, result := range results {
		if v, ok := c.footers[result[1]]; ok {
			c.footers[result[1]] = append(v, result[2])
		} else {
			c.footers[result[1]] = []string{result[2]}
		}
	}
	return c.footers[name]
}

// GetPositionNumber looks for Cr-Commit-Position or git-svn-id in commit
// message and returns number in that line.  If there are multiple matching
// lines, the last instance is returned.
func (c *GitCommit) GetPositionNumber() (int, error) {
	footers := c.GetFooters(gitCommitPositionFooterName)
	if len(footers) > 0 {
		lastFooter := footers[len(footers)-1]
		match := gitCommitPositionFormat.FindStringSubmatch(lastFooter)
		if len(match) > 0 {
			return strconv.Atoi(match[2])
		}
	}

	footers = c.GetFooters(svnCommitPositionFooterName)
	// Only first match is used
	if len(footers) > 0 {
		lastFooter := footers[len(footers)-1]
		match := svnCommitPositionFormat.FindStringSubmatch(lastFooter)
		if len(match) > 0 {
			return strconv.Atoi(match[2])
		}
	}
	return 0, errNoPositionFooter
}
