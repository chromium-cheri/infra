package coveragerules

import (
	"encoding/json"
	"infra/cros/internal/git"
	"io/fs"
	"os"
	"path/filepath"

	testpb "go.chromium.org/chromiumos/config/go/test/api"
	"google.golang.org/protobuf/encoding/protojson"
)

func ReadGenerated(dir string) ([]*testpb.CoverageRuleBqRow, error) {
	host, project, err := git.GetRemoteHostAndProject(dir)
	if err != nil {
		return nil, err
	}

	rows := make([]*testpb.CoverageRuleBqRow, 0)
	if err = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if d.IsDir() {
			return nil
		}

		repoRelativePath, err := git.GetRepoRelativePath(dir, path)
		if err != nil {
			return err
		}

		bytes, err := os.ReadFile(path)
		if err != nil {
			return err
		}

		unparsedRules := make([]json.RawMessage, 0)
		if err = json.Unmarshal(bytes, &unparsedRules); err != nil {
			return err
		}

		for _, unparsedRule := range unparsedRules {
			rule := &testpb.CoverageRule{}
			if err := protojson.Unmarshal(unparsedRule, rule); err != nil {
				return err
			}

			rows = append(rows, &testpb.CoverageRuleBqRow{
				Host:         host,
				Project:      project,
				Path:         repoRelativePath,
				CoverageRule: rule,
			})
		}

		return nil
	}); err != nil {
		return nil, err
	}

	return rows, nil
}
