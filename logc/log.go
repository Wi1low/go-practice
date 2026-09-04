// Package logc(log collector)
//
// Parsing concurrently log file and analyze it by module and level.
// Finally, output summary reports has been ordered.
package logc

import (
	"bufio"
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"sync"
)

var re = regexp.MustCompile(`^(\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}) \[(DEBUG|INFO|WARNING|ERROR)\] \[([A-Za-z]+)\] (.*)$`)

type FileStats struct {
	Path        string
	TotalLines  int
	ParsedLines int
	ByLevel     map[string]int
	ByModule    map[string]int
}

func NewFileStat() FileStats {
	return FileStats{
		ByLevel:  make(map[string]int, 64),
		ByModule: make(map[string]int, 64),
	}
}

type TotalStats struct {
	Files       int
	TotalLines  int
	ParsedLines int
	ByLevel     map[string]int
	ByModule    map[string]int
}

func NewTotalStats() TotalStats {
	return TotalStats{
		ByLevel:  make(map[string]int, 64),
		ByModule: make(map[string]int, 64),
	}
}

type LogParser struct {
	wg     sync.WaitGroup
	result chan FileStats
	// mu     sync.Mutex
}

func NewLogParser() *LogParser {
	return &LogParser{
		result: make(chan FileStats, 64),
	}
}

func (lp *LogParser) Run(root string) {

	ts := NewTotalStats()
	go func() {
		for stats := range lp.result {
			ts.Files++
			ts.TotalLines += stats.TotalLines
			ts.ParsedLines += stats.ParsedLines
			for k, v := range stats.ByLevel {
				ts.ByLevel[k] += v
			}
			for k, v := range stats.ByModule {
				ts.ByModule[k] += v
			}
		}
	}()
	filepath.WalkDir(root, lp.walk)
	fmt.Println("analyzing... it will take you  a little time")
	lp.wg.Wait()

	// summary digest
	fmt.Println("analyzing done")
	fmt.Println("====== LOG ANALYSIS REPORT======")
	fmt.Printf("Files scanned: %d\n", ts.Files)
	fmt.Printf("Total lines: %d\n", ts.TotalLines)
	fmt.Printf("Parsed lines: %d (%.1f)%%\n", ts.ParsedLines, float32(ts.ParsedLines)/float32(ts.TotalLines)*100)

	// level section
	fmt.Println("Level Summary (sorted by count decs):")
	keys := make([]string, 0, len(ts.ByLevel))
	for k := range ts.ByLevel {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		return ts.ByLevel[keys[i]] > ts.ByLevel[keys[j]]
	})
	for i, v := range keys {
		fmt.Printf("%s\t\t%d\n", v, ts.ByLevel[keys[i]])
	}

	// module sections
	fmt.Println("Module Summary (top 10, sorted by count decs):")
	keys = make([]string, 0, len(ts.ByModule))
	for k := range ts.ByModule {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		return ts.ByModule[keys[i]] > ts.ByModule[keys[j]]
	})
	// count := 0
	for i, v := range keys {
		if i >= 10 {
			break
		}
		fmt.Printf("%s\t\t%d\n", v, ts.ByModule[keys[i]])
	}
}
func (lp *LogParser) Close() {
	close(lp.result)
}
func (lp *LogParser) walk(path string, d fs.DirEntry, err error) error {
	if err != nil {
		fmt.Println(err)
		return nil
	}

	if d.IsDir() {
		return nil
	}

	name := d.Name()
	if filepath.Ext(name) != ".log" {
		return nil
	}

	dir, file := filepath.Split(path)
	lp.wg.Add(1)
	go func() {
		defer lp.wg.Done()
		log, err := fs.ReadFile(os.DirFS(dir), file)
		if err != nil {
			fmt.Printf("read file %s has error %v,and full path is %s", file, err, path)
		}
		reader := bytes.NewReader(log)
		scanner := bufio.NewScanner(reader)
		stats := NewFileStat()

		stats.Path = path
		for scanner.Scan() {
			line := scanner.Text()
			matches := re.FindStringSubmatch(line)
			// log regexp has four sections
			// matches[0] is full of singel log line
			// matches[1] is datetime
			// matches[2] is level
			// matches[3] is module
			// matches[4] is message

			// no matches case
			if matches != nil {
				stats.ParsedLines++
				stats.ByLevel[matches[2]]++
				stats.ByModule[matches[3]]++
			}

			stats.TotalLines++

		}
		if scanner.Err() != nil {
			fmt.Printf("scan the log file [%s] has error [%s]", file, scanner.Err().Error())
			// return
		}
		lp.result <- stats
	}()
	return nil
}
