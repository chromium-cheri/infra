// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"infra/tricium/api/v1"
	"io/ioutil"
	"log"
	"os"
	"path/filepath"
	"strings"
)

type commentFormats struct {
	singleLine     string
	multilineStart string
	multilineEnd   string
}

const (
	commentsJSONPath = "comment_formats.json"
	dictPath         = "dictionary.txt"
)

// TODO(diegomtzg): Do we want to keep a whitelist of words or just remove them from the dictionary?
var whitelistWords = []string{"gae"}
var textFileExts = []string{".txt", ".md"} // TODO(diegomtzg): Any other text files that we want to completely check?

func main() {
	inputDir := flag.String("input", "", "Path to root of Tricium input")
	outputDir := flag.String("output", "", "Path to root of Tricium output")
	flag.Parse()
	if flag.NArg() != 0 {
		log.Fatalf("Unexpected argument")
	}

	// Read Tricium input FILES data.
	input := &tricium.Data_Files{}
	if err := tricium.ReadDataType(*inputDir, input); err != nil {
		log.Fatalf("Failed to read FILES data: %v", err)
	}
	log.Printf("Read FILES data: %#v", input)

	dict := buildDict(dictPath)
	results := &tricium.Data_Results{}

	for _, file := range input.Files {
		if !file.IsBinary {
			analyzeFile(filepath.Join(*inputDir, file.Path), dict)
		}
	}

	// Write Tricium RESULTS data.
	path, err := tricium.WriteDataType(*outputDir, results)
	if err != nil {
		log.Fatalf("Failed to write RESULTS data: %v", err)
	}
	log.Printf("Wrote RESULTS data, path: %q, value: %+v\n", path, results)
}

// this/*is a multiline*/comment
func analyzeFile(filePath string, dict map[string][]string) []*tricium.Data_Comment {
	f := openFile(filePath)
	defer closeFile(f)

	lineno := 1
	var results []*tricium.Data_Comment
	scanner := bufio.NewScanner(f)
	txtDoc, inBlockComment, lastWordInBlock := false, false, false
	for scanner.Scan() {
		inSingleComment := false
		fileExt := filepath.Ext(filePath)

		// Check every word in a text document
		if inSlice(fileExt, textFileExts) {
			txtDoc = true
		}

		commentPatterns := getLangCommentPattern(fileExt)

		line := scanner.Text()
		words := strings.Fields(line) // Splits the line into words using whitespace characters

		// TODO: Maybe also check strings
		for _, word := range words {
			// Some languages don't have single line comments (i.e. HTML), so ignore this check.
			if len(commentPatterns.singleLine) > 0 && strings.Contains(word, commentPatterns.singleLine) {
				inSingleComment = true
				word = strings.Split(word, commentPatterns.singleLine)[1]
			} else if strings.Contains(word, commentPatterns.multilineStart) {
				// TODO(diegomtzg): I don't know who would do this but a line could have multiple block comments (currently not supported)
				inBlockComment = true
				word = strings.Split(word, commentPatterns.multilineStart)[1]
			}
			if strings.Contains(word, commentPatterns.multilineEnd) {
				lastWordInBlock = true
				word = strings.Split(word, commentPatterns.multilineEnd)[0]
			}

			if len(word) > 0 && (txtDoc || inSingleComment || inBlockComment) {
				if fixes, ok := dict[word]; ok {
					// If there is more than one fix and the last character of the last element of fixes
					// doesn't have a comma, the word has a reason to be disabled.
					if len(fixes) > 1 && !strings.HasSuffix(fixes[len(fixes)-1], ",") {
						log.Printf("SKIPPING: %q has a reason to be disabled "+
							"in the CodeSpell dictionary.", word)
					} else {
						// Get rid of trailing comma in last fix
						fixes[len(fixes)-1] = strings.Replace(fixes[len(fixes)-1], ",", "", -1)
						log.Printf("ADDING %q with fixes: %q\n", word, fixes)
						startChar, endChar := findWordInLine(word, line)
						results = append(results, &tricium.Data_Comment{
							Path: filePath,
							Message: fmt.Sprintf("%q is a possible misspelling of: %s", word,
								strings.Join(fixes, ", ")),
							Category:  "SpellChecker",
							StartLine: int32(lineno),
							EndLine:   int32(lineno),
							StartChar: int32(startChar),
							EndChar:   int32(endChar),
							// TODO: Add suggestions
						})
					}
				}
			}

			if lastWordInBlock {
				inBlockComment = false
				lastWordInBlock = false
			}
		}
		// Line ends, no longer in single-line comment
		inSingleComment = false
		lineno++
	}
	if err := scanner.Err(); err != nil {
		log.Fatalf("Failed to read file: %v, path: %s", err, filePath)
	}

	return results
}

// Finds the character range of a word in a given line.
func findWordInLine(word string, line string) (int, int) {
	startChar := strings.Index(line, word)
	if startChar == -1 {
		return 0, 0
	}
	return startChar, startChar + len(word)
}

// Checks whether a word is in the whitelist (case-insensitive) in case it is a misspelling
// according to CodeSpell but is used frequently in the codebase i.e. GAE.
func isWhitelisted(word string) bool {
	for _, w := range whitelistWords {
		if strings.EqualFold(w, word) {
			return true
		}
	}
	return false
}

func buildDict(dictPath string) map[string][]string {
	f := openFile(dictPath)
	defer closeFile(f)

	dictMap := make(map[string][]string)
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()

		// Misspellings are at data[0] and fixes are at data[1]
		data := strings.Split(line, "->")
		fixes := strings.Split(data[1], ", ")
		dictMap[data[0]] = fixes
	}
	if err := scanner.Err(); err != nil {
		log.Fatalf("Failed to read file: %v, path: %s", err, dictPath)
	}

	return dictMap
}

// Gets the appropriate comment pattern for the programming lanaguage determined by the given
// file extension.
func getLangCommentPattern(fileExt string) *commentFormats {
	commentFmtMap := loadCommentsJSONFile()
	cmtFormatEntry := commentFmtMap[fileExt]
	commentPatterns := &commentFormats{
		singleLine:     cmtFormatEntry["single-line"],
		multilineStart: cmtFormatEntry["multi-line start"],
		multilineEnd:   cmtFormatEntry["multi-line end"],
	}

	return commentPatterns
}

func loadCommentsJSONFile() map[string]map[string]string {
	var commentsMap map[string]map[string]string

	f := openFile(commentsJSONPath)
	defer closeFile(f)

	jsonBytes, _ := ioutil.ReadAll(f)
	if err := json.Unmarshal(jsonBytes, &commentsMap); err != nil {
		log.Fatalf("Failed to read JSON file: %v", err)
	}

	return commentsMap
}

func openFile(path string) *os.File {
	f, err := os.Open(path)
	if err != nil {
		log.Fatalf("Failed to open file: %v, path: %s", err, path)
	}
	return f
}

func closeFile(file *os.File) {
	if err := file.Close(); err != nil {
		log.Fatalf("Failed to close file: %v", err)
	}
}

// Checks whether a word is in a slice of strings (case-insensitive).
func inSlice(word string, arr []string) bool {
	for _, w := range arr {
		if strings.EqualFold(w, word) {
			return true
		}
	}
	return false
}
