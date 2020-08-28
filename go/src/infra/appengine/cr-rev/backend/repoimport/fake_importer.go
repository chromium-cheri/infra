package repoimport

import (
	"context"
	"infra/appengine/cr-rev/common"
)

var fakeImportExpectationKey = "repoimport.fakeImporter"

type fakeImporter struct {
	repo common.GitRepository
}

type callbackFunc func() error
type contextMap map[common.GitRepository]callbackFunc

// newFakeImporter initializes fakeImporter struct and returns its pointer.
// err is always nil.
//
// Callbacks are used to test call expectations, set via SetFakeRunCallback
// method.
func newFakeImporter(ctx context.Context, repo common.GitRepository) (importer, error) {
	return &fakeImporter{
		repo: repo,
	}, nil
}

// Run starts import of desired repository.
// A callback in context for the repo is called, if present.
func (imp *fakeImporter) Run(ctx context.Context) error {
	if v := ctx.Value(&fakeImportExpectationKey); v != nil {
		if m, ok := v.(contextMap); ok {
			f := m[imp.repo]
			if f != nil {
				return f()
			}
		}
	}
	return nil
}

// SetFakeRunCallback stores callback for `repo` into context. It's called each
// time there is Run call.
func SetFakeRunCallback(ctx context.Context, repo common.GitRepository, f func() error) context.Context {
	var m contextMap
	if v := ctx.Value(&fakeImportExpectationKey); v != nil {
		if mm, ok := v.(contextMap); ok {
			m = mm
		}
	}
	if m == nil {
		m = contextMap{
			repo: f,
		}
	} else {
		m[repo] = f
	}

	return context.WithValue(ctx, &fakeImportExpectationKey, m)
}
