package model

type Period string

const (
	Day  Period = "day"
	Week        = "week"
)

type DataSet map[string]float32

type Metric struct {
	Name     string             `json:"name"`
	Data     DataSet            `json:"data,omitempty"`
	Sections map[string]DataSet `json:"sections,omitempty"`
}

type Section struct {
	Name    string   `json:"name"`
	Metrics []Metric `json:"metrics"`
}
