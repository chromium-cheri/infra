package common

import (
	"fmt"
	"regexp"
	"strconv"
)

var footerFormat = regexp.MustCompile(`(?m)^([a-zA-Z0-9-_]+)\s*:\s*(.*)$`)
var gitCommitPositionFormat = regexp.MustCompile(`(.*)@{#(\d+)}`)
var svnCommitPositionFormat = regexp.MustCompile(`(.*)@(\d+)`)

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

// Footers parses git commit message and extracts desired footers. A footer
// must contain key and value separated with the colon.
func (c *GitCommit) Footers(name string) []string {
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

// PositionNumber looks for Cr-Commit-Position or git-svn-id in commit message
// and returns number in that line.
// If there are mutliple matching lines, only first one is returned.
func (c *GitCommit) PositionNumber() *int {
	header := c.Footers("Cr-Commit-Position")
	// Only first match is used
	if len(header) > 0 {
		match := gitCommitPositionFormat.FindStringSubmatch(header[0])
		if len(match) > 0 {
			v, err := strconv.Atoi(match[2])
			if err == nil {
				return &v
			}
		}
	}

	header = c.Footers("git-svn-id")
	// Only first match is used
	if len(header) > 0 {
		match := svnCommitPositionFormat.FindStringSubmatch(header[0])
		if len(match) > 0 {
			v, err := strconv.Atoi(match[2])
			if err == nil {
				return &v
			}
		}
	}
	return nil
}
