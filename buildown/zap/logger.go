package zap

import (
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"time"
)

type Level int8

func (l Level) String() string {
	switch {
	case l == LevelDebug:
		return "DEBUG"
	case l == LevelInfo:
		return "INFO"
	case l == LevelWarn:
		return "WARN"
	case l == LevelError:
		return "ERROR"
	default:
		return "UNKNOWN"
	}
}

const (
	LevelDebug Level = iota - 1
	LevelInfo
	LevelWarn
	LevelError
)

type Logger struct {
	writer io.Writer
	level  Level
	mu     sync.Mutex
}

func NewLogger(writer io.Writer, level Level) *Logger {
	if writer == nil {
		writer = os.Stderr
	}
	return &Logger{
		writer: writer,
		level:  level,
	}
}

func (l *Logger) log(lvl Level, msg string, fields ...Field) {
	if lvl < l.level {
		return
	}
	var b strings.Builder
	b.WriteString(time.Now().Format("2006-01-02T15:04:05"))
	b.WriteByte('\t')
	b.WriteString(lvl.String())
	b.WriteByte('\t')
	b.WriteString(msg)

	for _, f := range fields {
		b.WriteByte(' ')
		b.WriteString(f.Key)
		b.WriteByte('=')
		fmt.Fprint(&b, f.Value)
	}
	b.WriteByte('\n')

	l.mu.Lock()
	io.WriteString(l.writer, b.String())
	l.mu.Unlock()
}

func (l *Logger) Debug(msg string, fields ...Field) { l.log(LevelDebug, msg, fields...) }
func (l *Logger) Info(msg string, fields ...Field)  { l.log(LevelInfo, msg, fields...) }
func (l *Logger) Warn(msg string, fields ...Field)  { l.log(LevelWarn, msg, fields...) }
func (l *Logger) Error(msg string, fields ...Field) { l.log(LevelError, msg, fields...) }
