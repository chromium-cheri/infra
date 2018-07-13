package functions

import (
	"log"

	tricium "infra/tricium/api/v1"
)

type FilesAnalyzerFunc func(inputDir string, paths []string) ([]*tricium.Data_Comment, error)

func (fa FilesAnalyzerFunc) Run(dm *DataManager) error {
	input := &tricium.Data_Files{}
	dm.MustReadDataType(input)

	results := &tricium.Data_Results{
		Platforms: input.Platforms,
	}

	var paths []string
	for _, f := range dm.FilterFiles(input.Files) {
		paths = append(paths, f.Path)
	}

	if len(paths) > 0 {
		var err error
		results.Comments, err = fa(dm.InputDir, paths)
		if err != nil {
			return err
		}
	} else {
		log.Printf("No files to process after filtering.")
	}

	dm.MustWriteDataType(results)

	return nil
}
