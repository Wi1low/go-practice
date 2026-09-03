package chanproc

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"regexp"
	"sync"
)

var re = regexp.MustCompile(`^(\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}) \[(DEBUG|INFO|WARNING|ERROR)\] \[([A-Za-z]+)\] (.*)$`)

// 用 bufio.Scanner 逐行读取，每行写入 channel，读完关闭 channel
func Reader(ctx context.Context, r io.Reader) <-chan string {
	fmt.Println("start Reader process")
	ch := make(chan string, 512)
	go func() {
		defer close(ch)
		scanner := bufio.NewScanner(r)

		for scanner.Scan() {
			select {
			case <-ctx.Done():
				return
			case ch <- scanner.Text():
			}
		}
		if err := scanner.Err(); err != nil {
			log.Fatal("scanner error:", err)
		}

	}()
	return ch
}

// 正则解析每行，解析失败的行跳过（写入 stderr），成功写入 LogEntry channel
func Parser(ctx context.Context, in <-chan string) <-chan LogEntry {
	fmt.Println("start Parser process")
	logCh := make(chan LogEntry, 512)
	go func() {
		defer close(logCh)

		for {
			select {
			case <-ctx.Done():
				return
			case line, ok := <-in:
				if !ok {
					return
				}
				matchestr := re.FindStringSubmatch(line)
				if matchestr == nil {
					fmt.Fprintf(os.Stderr, "[%s] is mismatch", line)
					// new
					continue
				}
				logCh <- LogEntry{
					Timestamp: matchestr[1],
					Level:     matchestr[2],
					Module:    matchestr[3],
					Message:   matchestr[4],
				}

			}
		}
	}()
	return logCh
}

// 只保留 >= minLevel 的日志（DEBUG < INFO < WARNING < ERROR）
// 支持 fan-out：启动 N 个 filter goroutine 并行处理
func Filter(ctx context.Context, in <-chan LogEntry, minLevel string) <-chan LogEntry {
	logCh := make(chan LogEntry, 512)
	minLevelInt := levelToInt(minLevel)
	go func() {
		defer close(logCh)
		for {
			select {
			case <-ctx.Done():
				return
			case log, ok := <-in:
				if !ok {
					return
				}
				if levelToInt(log.Level) < minLevelInt {
					continue
				}
				logCh <- log

			}
		}
	}()
	return logCh
}

// 按 module 分组统计每模块的日志数量
// in channel 关闭后输出一个 Stats，然后关闭 out channel
func Aggregator(ctx context.Context, in <-chan LogEntry) <-chan Stats {
	schan := make(chan Stats, 1)

	go func() {
		defer close(schan)

		mcount := make(map[string]int, 512)
		total := 0
		for {
			select {
			case <-ctx.Done():
				return
			case log, ok := <-in:
				if !ok {
					schan <- Stats{
						ModuleCounts: mcount,
						Total:        total,
					}
					return
				}
				mcount[log.Module]++
				total++
			}
		}
	}()
	return schan
}

// 将 Stats 格式化写入 writer
func Sink(w io.Writer, in <-chan Stats) {

	for s := range in {
		fmt.Fprintln(w, "=== Log Statistics ===")
		fmt.Fprintf(w, "Module\t\tCount\n")
		fmt.Fprintf(w, "----\t\t----\n")
		for k, v := range s.ModuleCounts {
			fmt.Fprintf(w, "%s\t\t%d\n", k, v)
		}
		fmt.Fprintf(w, "Total filtered: %d\n", s.Total)
	}
}

func Merge(ctx context.Context, chans ...<-chan LogEntry) <-chan LogEntry {
	logCh := make(chan LogEntry, 512)
	var wg sync.WaitGroup
	wg.Add(len(chans))

	for _, ch := range chans {
		go func(c <-chan LogEntry) {
			defer wg.Done()
			for {
				select {
				case <-ctx.Done():
					return
				case log, ok := <-c:
					if !ok {
						return
					}
					select {
					case <-ctx.Done():
						return
					case logCh <- log:
					}
				}
			}

		}(ch)
	}
	wg.Wait()

	go func() {
		wg.Wait()
		close(logCh)
	}()
	return logCh
}
