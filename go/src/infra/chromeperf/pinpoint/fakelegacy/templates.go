package fakelegacy

import (
	"io"
	"path/filepath"
	"text/template"

	"go.chromium.org/luci/common/errors"
)

type Templates struct {
	Job Template
}

type Template struct {
	tmpls *template.Template
	name  string
}

func (t *Template) Execute(dst io.Writer, data interface{}) error {
	return t.tmpls.ExecuteTemplate(dst, t.name, data)
}

func loadTemplates(dir string) (*Templates, error) {
	tmpls := template.New("fakelegacy-templates")
	tmpls, err := tmpls.ParseGlob(filepath.Join(dir, "*.tmpl"))
	if err != nil {
		return nil, errors.Annotate(err, "failed to loadTemplates").Err()
	}
	return &Templates{
		Job: Template{tmpls, "job.tmpl"},
	}, nil
}
