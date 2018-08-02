// Copyright 2018 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"io/ioutil"
	"log"
	"os"
	"path/filepath"
	"strings"

	"infra/tricium/api/v1"
	"regexp"
)

type commentFormat struct {
	singleLine     string
	multilineStart string
	multilineEnd   string
}

const (
	commentsJSONPath = "comment_formats.json"
	dictPath         = "dictionary.txt"
)

var whitelistWords = []string{"gae"}
var textFileExts = []string{".txt", ".md"}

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

	// Note: The Makefile should be run every certain period of time
	// so that the dictionary can be updated.
	dict := buildDict(dictPath)
	results := &tricium.Data_Results{}

	for _, file := range input.Files {
		if !file.IsBinary {
			p := filepath.Join(*inputDir, file.Path)

			f := openFileOrDie(p)
			defer closeFileOrDie(f)

			analyzeFile(bufio.NewScanner(f), p, dict, results)
		}
	}

	// Write Tricium RESULTS data.
	path, err := tricium.WriteDataType(*outputDir, results)
	if err != nil {
		log.Fatalf("Failed to write RESULTS data: %v", err)
	}
	log.Printf("Wrote RESULTS data, path: %q, value: %+v\n", path, results)
}

func analyzeFile(scanner *bufio.Scanner, filePath string, dict map[string][]string,
	results *tricium.Data_Results) {
	lineno := 1
	checkEveryWord, inSingleComment, inBlockComment, prevWasBlock, lastWordInBlock := false, false, false, false, false
	fileExt := filepath.Ext(filePath)

	// Check every word in files with no extension
	if fileExt == "" {
		checkEveryWord = true
	}

	// The analyzer should check every word if the file is a text document.
	if inSlice(fileExt, textFileExts) {
		checkEveryWord = true
	}

	// TODO(diegomtzg): Also check string literals, not just comments.
	commentPatterns := getLangCommentPattern(fileExt)

	for scanner.Scan() {
		line := scanner.Text()
		words := strings.Fields(line)

		// There could be multiple comments in a single word (see tests). Split by the comment format.
		var splitWords []string
		for _, word := range words {
			if !checkEveryWord {
				// Some languages don't have single line comments (e.g. HTML), so ignore this check.
				inSingleComment = len(commentPatterns.singleLine) > 0 && strings.Contains(line, commentPatterns.singleLine)

				if strings.Contains(word, commentPatterns.multilineStart) {
					inBlockComment = true // Not set to false unless a multiline end is found
				}

				// The first comment pattern takes precedence over the second
				if !prevWasBlock && inSingleComment && inBlockComment {
					if strings.Index(word, commentPatterns.singleLine) <
						strings.Index(word, commentPatterns.multilineStart) {
						inBlockComment = false
						prevWasBlock = false
					} else {
						inSingleComment = false
					}
				}

				// Separate block comments (in the same word)
				if inBlockComment {
					splitWords = strings.Split(word, commentPatterns.multilineStart)
					for idx, splitWord := range splitWords {
						if len(splitWord) > 0 && strings.Contains(splitWord, commentPatterns.multilineEnd) {
							lastWordInBlock = true
							splitWords[idx] = strings.Split(splitWord, commentPatterns.multilineEnd)[0]
						}
					}
				}

				// Commented words are all the words after the first single line comment pattern.
				// If inSingleComment is true, there should always be an element at index 1.
				if inSingleComment {
					if strings.Contains(word, commentPatterns.singleLine) {
						splitWords = []string{strings.SplitN(word, commentPatterns.singleLine, 2)[1]}
					} else {
						splitWords = []string{word}
					}
				}
			}

			// Replace all comment pattern characters with spaces to get individual words to check.
			var wordsToCheck []string
			for _, splitWord := range splitWords {
				reg, err := regexp.Compile(fmt.Sprintf("[%s%s%s]", commentPatterns.singleLine,
					commentPatterns.multilineStart, commentPatterns.multilineEnd))
				if err != nil {
					log.Fatal(err)
				}

				wordsToCheck = append(wordsToCheck, strings.Fields(reg.ReplaceAllString(splitWord, " "))...)
			}

			// TODO: Not checking last word in block
			// Check each word against the dictionary of common misspellings.
			for _, wordtoCheck := range wordsToCheck {
				if len(wordtoCheck) > 0 && (checkEveryWord || inSingleComment || inBlockComment) {
					if fixes, ok := dict[wordtoCheck]; ok && !inSlice(word, whitelistWords) {
						if comment := buildMisspellingComment(wordtoCheck, fixes, line, lineno, filePath); comment != nil {
							results.Comments = append(results.Comments, comment)
						}
					}
				}
			}

			if lastWordInBlock {
				inBlockComment = false
				prevWasBlock = false
				lastWordInBlock = false
			}
		}

		if inBlockComment {
			prevWasBlock = true
		}

		// Line ends, no longer in single-line comment.
		inSingleComment = false
		lineno++
	}
	if err := scanner.Err(); err != nil {
		log.Fatalf("Failed to read file: %v, path: %s", err, filePath)
	}
}

// Finds the character range of a word in a given line.
func findWordInLine(word string, line string) (int, int) {
	startChar := strings.Index(line, word)
	if startChar == -1 {
		return 0, 0
	}
	return startChar, startChar + len(word)
}

func buildDict(dictPath string) map[string][]string {
	f := openFileOrDie(dictPath)
	defer closeFileOrDie(f)

	dictMap := make(map[string][]string)
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()

		// Misspellings are at data[0] and fixes are at data[1].
		data := strings.Split(line, "->")
		fixes := strings.Split(data[1], ", ")
		dictMap[data[0]] = fixes
	}
	if err := scanner.Err(); err != nil {
		log.Fatalf("Failed to read file: %v, path: %s", err, dictPath)
	}

	return dictMap
}

func buildMisspellingComment(misspelling string, fixes []string, line string, lineno int,
	path string) *tricium.Data_Comment {
	// If there is more than one fix and the last character of the last element of fixes
	// doesn't have a comma, the word has a reason to be disabled.
	if len(fixes) > 1 && !strings.HasSuffix(fixes[len(fixes)-1], ",") {
		log.Printf("SKIPPING: %q has a reason to be disabled "+
			"in the CodeSpell dictionary.", misspelling)
		return nil
	}

	// Get rid of trailing comma in last fix.
	fixes[len(fixes)-1] = strings.Replace(fixes[len(fixes)-1], ",", "", -1)
	log.Printf("ADDING %q with fixes: %q\n", misspelling, fixes)
	startChar, endChar := findWordInLine(misspelling, line)

	var suggestions []*tricium.Data_Suggestion
	for _, fix := range fixes {
		suggestions = append(suggestions, &tricium.Data_Suggestion{
			Description: fmt.Sprintf("Misspelling fix suggestion"),
			Replacements: []*tricium.Data_Replacement{
				{
					Path:        path,
					Replacement: fix,
					StartLine:   int32(lineno),
					EndLine:     int32(lineno),
					StartChar:   int32(startChar),
					EndChar:     int32(startChar + len(fix)),
				},
			},
		})
	}

	return &tricium.Data_Comment{
		Path: path,
		Message: fmt.Sprintf("%q is a possible misspelling of: %s", misspelling,
			strings.Join(fixes, ", ")),
		Category:    "SpellChecker",
		StartLine:   int32(lineno),
		EndLine:     int32(lineno),
		StartChar:   int32(startChar),
		EndChar:     int32(endChar),
		Suggestions: suggestions,
	}
}

// Gets the appropriate comment pattern for the programming lanaguage determined by the given
// file extension.
func getLangCommentPattern(fileExt string) *commentFormat {
	commentFmtMap := loadCommentsJSONFile()
	cmtFormatEntry := commentFmtMap[fileExt]
	commentPatterns := &commentFormat{
		singleLine:     cmtFormatEntry["single-line"],
		multilineStart: cmtFormatEntry["multi-line start"],
		multilineEnd:   cmtFormatEntry["multi-line end"],
	}

	return commentPatterns
}

func loadCommentsJSONFile() map[string]map[string]string {
	var commentsMap map[string]map[string]string

	f := openFileOrDie(commentsJSONPath)
	defer closeFileOrDie(f)

	jsonBytes, _ := ioutil.ReadAll(f)
	if err := json.Unmarshal(jsonBytes, &commentsMap); err != nil {
		log.Fatalf("Failed to read JSON file: %v", err)
	}

	return commentsMap
}

func openFileOrDie(path string) *os.File {
	f, err := os.Open(path)
	if err != nil {
		log.Fatalf("Failed to open file: %v, path: %s", err, path)
	}
	return f
}

func closeFileOrDie(file *os.File) {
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
