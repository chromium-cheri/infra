package fetcher

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"cloud.google.com/go/storage"
	"go.chromium.org/infra/fleet_pipeline/internal/pipelinedata"
)

// FileSource represents a source of data that can be opened for reading.
type FileSource interface {
	// Open opens the data source and returns an io.ReadCloser.
	Open(ctx context.Context) (io.ReadCloser, error)
}

// GCSFile represents a file in Google Cloud Storage.
type GCSFile struct {
	BucketName string
	ObjectName string
}

// LocalFile represents a file in the local file system.
type LocalFile struct {
	FilePath string
}

// FileParser is a function type that parses data from an io.Reader into a *pipelinedata.Table.
type FileParser func(ctx context.Context, reader io.Reader) (*pipelinedata.Table, error)

// FileFetcher fetches data from a FileSource using a FileParser.
type FileFetcher struct {
	Source FileSource
	Parser FileParser
}

// Open opens a GCS file and returns an io.ReadCloser.
func (g *GCSFile) Open(ctx context.Context) (io.ReadCloser, error) {
	client, err := storage.NewClient(ctx)
	if err != nil {
		return nil, fmt.Errorf("storage.NewClient: %v", err)
	}

	rc, err := client.Bucket(g.BucketName).Object(g.ObjectName).NewReader(ctx)
	if err != nil {
		return nil, fmt.Errorf("Bucket(%v).Object(%v).NewReader: %v", g.BucketName, g.ObjectName, err)
	}
	return rc, nil
}

// Open opens a local file and returns an io.ReadCloser.
func (l *LocalFile) Open(ctx context.Context) (io.ReadCloser, error) {
	reader, err := os.Open(l.FilePath)
	if err != nil {
		return nil, fmt.Errorf("os.Open: %v", err)
	}
	return reader, nil
}

type MemFile struct {
	Content string
}

func (f *MemFile) Open(ctx context.Context) (io.ReadCloser, error) {
	return io.NopCloser(strings.NewReader(f.Content)), nil

}

// NewFileFetcher creates a new FileFetcher with the given FileSource and FileParser.
func NewFileFetcher(source FileSource, parser FileParser) *FileFetcher {
	return &FileFetcher{Source: source, Parser: parser}
}

func NewFileFetcherFromContent(content string) *FileFetcher {
	source := &MemFile{Content: content}
	return NewFileFetcher(source, CSVParser)
}

func NewFileFetcherFromPath(filePath string) (*FileFetcher, error) {
	if filePath == "" {
		return nil, fmt.Errorf("empty filepath")
	}

	var source FileSource
	if strings.HasPrefix(filePath, "gs://") {
		// GCS file path: gs://bucket/object
		parts := strings.SplitN(strings.TrimPrefix(filePath, "gs://"), "/", 2)
		if len(parts) != 2 {
			return nil, fmt.Errorf("Invalid GCS path: %s", filePath)
		}
		source = &GCSFile{BucketName: parts[0], ObjectName: parts[1]}
	} else {
		// Local file path
		source = &LocalFile{FilePath: filePath}
	}

	var parser FileParser
	if strings.HasSuffix(filePath, ".json") {
		parser = JSONParser
	} else if strings.HasSuffix(filePath, ".csv") {
		parser = CSVParser
	} else {
		return nil, fmt.Errorf("Unsupported file type: %s", filePath)
	}

	return NewFileFetcher(source, parser), nil

}

// Fetch fetches data from the FileSource using the FileParser and returns a *pipelinedata.Table.
func (f *FileFetcher) Fetch(ctx context.Context) (*pipelinedata.Table, error) {
	reader, err := f.Source.Open(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to open file source: %v", err)
	}
	defer reader.Close()

	return f.Parser(ctx, reader)
}

// JSONParser parses JSON data from an io.Reader and returns a *pipelinedata.Table.
func JSONParser(ctx context.Context, reader io.Reader) (*pipelinedata.Table, error) {
	decoder := json.NewDecoder(reader)
	var rows []pipelinedata.PipelineTableRow

	err := decoder.Decode(&rows)
	if err != nil {
		return nil, fmt.Errorf("json.Decode: %v", err)
	}

	if len(rows) == 0 {
		return &pipelinedata.Table{}, nil
	}

	columns := make([]string, 0, len(rows[0]))
	for k := range rows[0] {
		columns = append(columns, k)
	}

	return &pipelinedata.Table{
		Columns: columns,
		Rows:    rows,
	}, nil
}

// CSVParser parses CSV data from an io.Reader and returns a *pipelinedata.Table.
func CSVParser(ctx context.Context, reader io.Reader) (*pipelinedata.Table, error) {
	csvReader := csv.NewReader(reader)
	records, err := csvReader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("csv.ReadAll: %v", err)
	}

	if len(records) == 0 {
		return &pipelinedata.Table{}, nil
	}

	columns := records[0]
	rows := make([]pipelinedata.PipelineTableRow, 0, len(records)-1)

	for i := 1; i < len(records); i++ {
		row := make(map[string]interface{})
		for j, value := range records[i] {
			row[columns[j]] = value
		}
		rows = append(rows, row)
	}

	return &pipelinedata.Table{
		Columns: columns,
		Rows:    rows,
	}, nil
}
