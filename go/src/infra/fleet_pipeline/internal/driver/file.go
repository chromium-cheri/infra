package driver

import (
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strings"
	"text/template"

	"cloud.google.com/go/storage"
	"go.chromium.org/infra/fleet_pipeline/internal/pipelinedata"
)

// Example templateString (CSV if empty):
// `
// {{range .Rows}}
// {{with .}}
// {{- if isset . "Name"}}Name: {{.Name}}, {{end}}
// {{- if isset . "Age"}}Age: {{.Age}}, {{end}}
// {{- if isset . "City"}}City: {{.City}}{{end}}
// {{end}}
// {{end}}
// `
type File struct {
	path     string
	template string
}

func NewFile(path, template string) *File {
	return &File{
		path:     path,
		template: template,
	}
}

func (f *File) Drive(ctx context.Context, t *pipelinedata.Table) (string, error) {
	var writer io.Writer
	var content string

	if f.path == "-" {
		// Buffer to store the output when path is "-"
		contentBuilder := strings.Builder{}
		writer = &contentBuilder
	} else if strings.HasPrefix(f.path, "gs://") {
		return "", f.uploadToGCS(ctx, t)
	} else {
		file, err := os.Create(f.path)
		if err != nil {
			return "", fmt.Errorf("failed to create file: %w", err)
		}
		defer file.Close()
		writer = file
	}

	if f.template == "" {
		if err := writeCSVToWriter(writer, t); err != nil {
			return "", err
		}
	} else {
		if err := executeTemplateToWriter(writer, t, f.template); err != nil {
			return "", err
		}
	}

	if f.path == "-" {
		content = writer.(*strings.Builder).String()
	}

	return content, nil
}

// ... (uploadToGCS, parseGCSPath, writeCSVToWriter, executeTemplateToWriter remain the same) ...

func (f *File) uploadToGCS(ctx context.Context, t *pipelinedata.Table) error {
	client, err := storage.NewClient(ctx)
	if err != nil {
		return fmt.Errorf("failed to create GCS client: %w", err)
	}
	defer client.Close()

	bucketName, objectName, err := f.parseGCSPath()
	if err != nil {
		return err
	}

	wc := client.Bucket(bucketName).Object(objectName).NewWriter(ctx)
	defer wc.Close()

	if f.template == "" {
		return writeCSVToWriter(wc, t)
	}

	return executeTemplateToWriter(wc, t, f.template)
}

func (f *File) parseGCSPath() (string, string, error) {
	parts := strings.SplitN(strings.TrimPrefix(f.path, "gs://"), "/", 2)
	if len(parts) != 2 {
		return "", "", fmt.Errorf("invalid GCS path format: %s", f.path)
	}
	return parts[0], parts[1], nil
}

func writeCSVToWriter(w io.Writer, t *pipelinedata.Table) error {
	writer := csv.NewWriter(w)
	defer writer.Flush()

	if err := writer.Write(t.Columns); err != nil {
		return fmt.Errorf("failed to write CSV headers: %w", err)
	}

	for _, row := range t.Rows {
		csvRow := make([]string, len(t.Columns))
		for i, col := range t.Columns {
			if val, ok := row[col]; ok {
				csvRow[i] = fmt.Sprintf("%v", val)
			}
		}
		if err := writer.Write(csvRow); err != nil {
			return fmt.Errorf("failed to write CSV row: %w", err)
		}
	}
	return nil
}

func executeTemplateToWriter(w io.Writer, t *pipelinedata.Table, tmplString string) error {
	tmpl, err := template.New("output").Funcs(template.FuncMap{
		"isset": func(m map[string]interface{}, key string) bool {
			_, ok := m[key]
			return ok
		},
	}).Parse(tmplString)
	if err != nil {
		return fmt.Errorf("failed to parse template: %w", err)
	}

	err = tmpl.Execute(w, t)
	if err != nil {
		return fmt.Errorf("failed to execute template: %w", err)
	}

	return nil
}
