package zap

import (
	"os"
	"testing"
)

func TestLogger(t *testing.T) {
	logger := NewLogger(os.Stdout, LevelInfo)

	logger.Info("hello")
	logger.Info("hello", String("app", "key"), Int("port", 8080))
	logger.Warn("something went wrong")
	logger.Error("unexcepted error")
}
