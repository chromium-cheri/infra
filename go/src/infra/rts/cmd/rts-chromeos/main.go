package main

import (
	"compress/gzip"
	"encoding/csv"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	evalpb "infra/rts/presubmit/eval/proto"

	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/known/durationpb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type TestHistoryRow struct {
	OrchId      int
	OrchEndTime time.Time
	TestName    string
	Board       string
	Host        string
	Project     string
	Change      int
	Patchset    int
	Files       []string
}

func parseCsvToTestHistoryRows(input *csv.Reader) ([]*TestHistoryRow, error) {
	testHistoryRows := make([]*TestHistoryRow, 0)
	for {
		rawRow, err := input.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}

		orchId, err := strconv.Atoi(rawRow[0])
		if err != nil {
			return nil, err
		}

		orchEndTimeUnixSeconds, err := strconv.Atoi(rawRow[1])
		if err != nil {
			return nil, err
		}

		change, err := strconv.Atoi(rawRow[6])
		if err != nil {
			return nil, err
		}

		patchset, err := strconv.Atoi(rawRow[7])
		if err != nil {
			return nil, err
		}

		filesReader := csv.NewReader(strings.NewReader(rawRow[8]))
		files, err := filesReader.Read()
		if err != nil {
			return nil, err
		}

		testHistoryRow := &TestHistoryRow{
			OrchId:      orchId,
			OrchEndTime: time.Unix(int64(orchEndTimeUnixSeconds), 0),
			TestName:    rawRow[2],
			Board:       rawRow[3],
			Host:        rawRow[4],
			Project:     rawRow[5],
			Change:      change,
			Patchset:    patchset,
			Files:       files,
		}

		testHistoryRows = append(testHistoryRows, testHistoryRow)
	}
	return testHistoryRows, nil
}

func testHistoryRowToRejectionsAndTestDurations(testHistoryRows []*TestHistoryRow) ([]*evalpb.Rejection, []*evalpb.TestDurationRecord) {
	orchIdToTestHistoryRows := make(map[int][]*TestHistoryRow)

	for _, thr := range testHistoryRows {
		if _, present := orchIdToTestHistoryRows[thr.OrchId]; !present {
			orchIdToTestHistoryRows[thr.OrchId] = make([]*TestHistoryRow, 0)
		}

		orchIdToTestHistoryRows[thr.OrchId] = append(orchIdToTestHistoryRows[thr.OrchId], thr)
	}

	rejections := make([]*evalpb.Rejection, 0)
	testDurationRecords := make([]*evalpb.TestDurationRecord, 0)
	for _, thrs := range orchIdToTestHistoryRows {
		patchsets := make([]*evalpb.GerritPatchset, 0)
		testVariants := make([]*evalpb.TestVariant, 0)
		testDurations := make([]*evalpb.TestDuration, 0)

		for _, thr := range thrs {
			changedFiles := make([]*evalpb.SourceFile, 0)
			for _, file := range thr.Files {
				changedFile := &evalpb.SourceFile{
					Repo: thr.Project,
					Path: file,
				}
				changedFiles = append(changedFiles, changedFile)
			}

			patchset := &evalpb.GerritPatchset{
				Change: &evalpb.GerritChange{
					Host:    thr.Host,
					Project: thr.Project,
					Number:  int64(thr.Change),
				},
				Patchset:     int64(thr.Patchset),
				ChangedFiles: changedFiles,
			}

			patchsets = append(patchsets, patchset)

			testVariant := &evalpb.TestVariant{
				Id:      thr.TestName,
				Variant: []string{fmt.Sprintf("board:%s", thr.Board)},
			}
			testVariants = append(testVariants, testVariant)

			testDuration := &evalpb.TestDuration{
				TestVariant: testVariant,
				Duration:    durationpb.New(time.Second),
			}
			testDurations = append(testDurations, testDuration)
		}

		rejection := &evalpb.Rejection{
			Patchsets:          patchsets,
			Timestamp:          timestamppb.New(thrs[0].OrchEndTime),
			FailedTestVariants: testVariants,
		}
		rejections = append(rejections, rejection)

		testDurationRecord := &evalpb.TestDurationRecord{
			Patchsets:     patchsets,
			TestDurations: testDurations,
		}
		testDurationRecords = append(testDurationRecords, testDurationRecord)
	}
	return rejections, testDurationRecords
}

type JsonlGzWriter struct {
	gz *gzip.Writer
}

func NewWriter(w io.Writer) *JsonlGzWriter {
	return &JsonlGzWriter{gz: gzip.NewWriter(w)}
}

func (jlgz *JsonlGzWriter) Write(m protoreflect.ProtoMessage) error {
	protoBytes, err := protojson.Marshal(m)
	if err != nil {
		return err
	}

	if _, err := jlgz.gz.Write(protoBytes); err != nil {
		return err
	}

	if _, err := jlgz.gz.Write([]byte{'\n'}); err != nil {
		return err
	}

	return nil
}

func (jlgz *JsonlGzWriter) Close() error {
	return jlgz.gz.Close()
}

func main() {
	inputCsv := flag.String("input-csv", "", "Path to the input test history csv.")
	outputRejections := flag.String("output-rejections", "", "Path to the output the Rejections protos to, as jsonl.gz.")
	outputDurations := flag.String("output-durations", "", "Path to the output the TestDurationRecord protos to, as jsonl.gz.")

	flag.Parse()

	if len(*inputCsv) == 0 {
		log.Fatalln("-input-csv required.")
	}

	if len(*outputRejections) == 0 {
		log.Fatalln("-output-rejections required.")
	}

	if len(*outputDurations) == 0 {
		log.Fatalln("-output-durations required.")
	}

	inputCsvFile, err := os.Open(*inputCsv)
	if err != nil {
		log.Fatalln(err)
	}
	defer inputCsvFile.Close()

	inputCsvReader := csv.NewReader(inputCsvFile)
	testHistoryRows, err := parseCsvToTestHistoryRows(inputCsvReader)
	if err != nil {
		log.Fatalln(err)
	}
	log.Printf("Parsed %d rows from input csv\n", len(testHistoryRows))

	rejections, testDurations := testHistoryRowToRejectionsAndTestDurations(testHistoryRows)
	log.Printf("Converted to %d Rejection protos and %d TestDurationRecord protos\n", len(rejections), len(testDurations))

	outputRejectionsFile, err := os.Create(*outputRejections)
	if err != nil {
		log.Fatalln(err)
	}
	defer outputRejectionsFile.Close()

	outputRejectionsJsonlGzWriter := NewWriter(outputRejectionsFile)
	defer outputRejectionsJsonlGzWriter.Close()

	for _, r := range rejections {
		if err := outputRejectionsJsonlGzWriter.Write(r); err != nil {
			log.Fatalln(err)
		}
	}

	outputDurationsFile, err := os.Create(*outputDurations)
	if err != nil {
		log.Fatalln(err)
	}
	defer outputDurationsFile.Close()

	outputDurationsJsonlGzWriter := NewWriter(outputDurationsFile)
	defer outputDurationsJsonlGzWriter.Close()

	for _, d := range testDurations {
		if err := outputDurationsJsonlGzWriter.Write(d); err != nil {
			log.Fatalln(err)
		}
	}
}
