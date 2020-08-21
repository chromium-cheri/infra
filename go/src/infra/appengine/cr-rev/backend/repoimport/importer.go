package repoimport

import (
	"context"
	"infra/appengine/cr-rev/common"
)

var importerKey = "repoimport.Importer"

type importer interface {
	// Starts importing desired repository
	Run(context.Context) error
}

type importerFactory func(context.Context, common.GitRepository) (importer, error)

// getImporter returns a new instance of importer. If context doesn't have
// override value set, it defaults to Gitiles Importer.
func getImporter(ctx context.Context, repo common.GitRepository) (imp importer, err error) {
	if v := ctx.Value(&importerKey); v != nil {
		if f, ok := v.(importerFactory); ok {
			imp, err = f(ctx, repo)
		}
	}
	if imp == nil {
		return newGitilesImporter(ctx, repo)
	}
	return
}

// setImporterFactory stores importerFactory into context. Useful for
// overriding default behavior in unit tests.
func setImporterFactory(ctx context.Context, f importerFactory) context.Context {
	return context.WithValue(ctx, &importerKey, f)
}
