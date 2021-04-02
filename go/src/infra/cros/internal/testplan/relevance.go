package testplan

import (
	"infra/tools/dirmd"
	"regexp"
	"strings"

	"go.chromium.org/chromiumos/config/go/test/plan"
)

type projectMappingInfo struct {
	AffectedFiles []string
	Mapping       *dirmd.Mapping
}

func relevantSourceTestPlans(projectMappingInfo *projectMappingInfo) ([]*plan.SourceTestPlan, error) {
	plans := make(map[*plan.SourceTestPlan]bool)
	for _, file := range projectMappingInfo.AffectedFiles {
		longestMatchingDir := ""
		for dir := range projectMappingInfo.Mapping.Dirs {
			if strings.Contains(file, dir) && len(dir) > len(longestMatchingDir) {
				longestMatchingDir = dir
			}
		}

		if len(longestMatchingDir) == 0 {
			longestMatchingDir = "."
		}

		sourceTestPlans := projectMappingInfo.Mapping.Dirs[longestMatchingDir].GetChromeos().GetCq().GetSourceTestPlans()

		for _, plan := range sourceTestPlans {
			fileExcluded := false
			for _, re := range plan.GetPathRegexpExcludes() {
				matched, err := regexp.MatchString(re, file)
				if err != nil {
					return nil, err
				}

				if matched {
					fileExcluded = true
					continue
				}
			}

			if fileExcluded {
				continue
			}

			fileIncluded := len(plan.GetPathRegexps()) == 0
			for _, re := range plan.GetPathRegexps() {
				matched, err := regexp.MatchString(re, file)
				if err != nil {
					return nil, err
				}

				if matched {
					fileIncluded = true
					continue
				}
			}

			if fileIncluded {
				plans[plan] = true
			}
		}
	}

	plansSlice := make([]*plan.SourceTestPlan, 0)
	for plan := range plans {
		plansSlice = append(plansSlice, plan)
	}
	return plansSlice, nil
}
