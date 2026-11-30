package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"regexp"
	"sort"
	"strings"
	"time"
)

type Result struct {
	LogFile       string
	Time          string
	Origin        string
	CorrelationId string
	LineNumber    int
	Error         string
	Frequency     int
}

func main() {
	var directory = os.Args[1]
	if len(directory) == 0 {
		directory = "."
	}
	log.Println("Parsing log files in", directory)

	var files, err = os.ReadDir(directory)
	if err != nil {
		log.Fatalln(err)
	}

	var fileInfos = make([]os.FileInfo, 0)
	for _, file := range files {
		var fileInfo, err = file.Info()
		if err != nil {
			log.Fatalln(err)
		}
		fileInfos = append(fileInfos, fileInfo)
	}

	// Sort in ascending order
	sort.Slice(fileInfos, func(i, j int) bool {
		return fileInfos[i].ModTime().Before(fileInfos[j].ModTime())
	})
	counts := make(map[string]*Result)
	total := 0
	for _, fileInfo := range fileInfos {
		total += readFile(directory+string(os.PathSeparator)+fileInfo.Name(), counts)
	}
	fmt.Printf("Number of errors: %d\n", total)
	results := make([]Result, 0, len(counts))
	for _, result := range counts {
		results = append(results, *result)
	}

	// Sort Results by frequency
	sort.Slice(results, func(i, j int) bool {
		return results[i].Frequency > results[j].Frequency
	})

	// Write results as JSON to file
	file, _ := json.MarshalIndent(results, "", " ")
	var now = time.Now().Format("2006-02-01")
	var outputFileName = "results" + now + ".json"
	var wd, _ = os.Getwd()
	_ = os.WriteFile(outputFileName, file, 0200)
	fmt.Println(fmt.Sprintf("Output Filename is %s", wd+string(os.PathSeparator)+outputFileName))
}

func readFile(name string, counts map[string]*Result) int {
	fileContents, err := os.ReadFile(name)
	if err != nil {
		log.Fatalln(err)
	}
	fmt.Printf("Filename is %s\n", name)
	total := 0
	for i, line := range strings.Split(string(fileContents), "\n") {
		line = strings.TrimSuffix(line, "\r")
		if !strings.Contains(line, "ERROR") && !strings.Contains(line, "FATAL") {
			continue
		}
		total++
		message := parseError(line)
		key := message
		if key == "" {
			key = line
		}
		if len(key) > 50 {
			key = key[:50]
		}
		if counts[key] == nil {
			counts[key] = &Result{
				LogFile: name, LineNumber: i + 1, Error: message,
				Time: parseTime(line), Origin: parseOrigin(line),
				CorrelationId: parseCorrelationId(line),
			}
		}
		counts[key].Frequency++
	}
	return total
}

func parseTime(error string) string {

	// Regular expression to match everything before the first square bracket
	re := regexp.MustCompile(`^(.*?)\s*\[`)

	// Find the match
	match := re.FindStringSubmatch(error)

	// Check if a match is found
	if len(match) > 1 {
		// Print the part before the first square bracket
		return match[1]
	}
	return ""
}

func parseOrigin(error string) string {

	// Regular expression to match the content inside the first square bracket
	re := regexp.MustCompile(`\[(.*?)\]`)

	// Find the first match
	match := re.FindStringSubmatch(error)

	// Check if a match is found
	if len(match) > 1 {
		// Print the content inside the first square bracket
		return match[1]
	}
	return ""
}

func parseCorrelationId(error string) string {

	// Regular expression to match the content inside square brackets
	re := regexp.MustCompile(`\[(.*?)\]`)

	// Find all matches
	matches := re.FindAllStringSubmatch(error, -1)

	// Check if there are at least two matches
	if len(matches) >= 2 {
		// Print the content inside the second square bracket
		return matches[1][1]
	}
	return ""
}

func parseError(error string) string {

	// Regular expression to match content within square brackets
	re := regexp.MustCompile(`\[(.*?)\]`)

	// Find all matches
	matches := re.FindAllStringSubmatchIndex(error, -1)

	// Check if there are at least three matches
	if len(matches) >= 3 {
		// Get the position right after the third match (after the closing bracket)
		errorIndex := matches[2][1]
		return error[errorIndex:]
	}
	return ""
}
