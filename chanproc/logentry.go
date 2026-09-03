package chanproc

const (
	DEBUG = iota
	INFO
	WARNING
	ERROR
)

var levelIntMap = map[int]string{
	0: "DEBUG",
	1: "INFO",
	2: "WARNING",
	3: "ERROR",
}
var levelStrMap = map[string]int{
	"DEBUG":   0,
	"INFO":    1,
	"WARNING": 2,
	"ERROR":   3,
}

func levelToStr(level int) string {
	str, ok := levelIntMap[level]
	if !ok {
		return "UNKOWN"
	}
	return str
}
func levelToInt(str string) int {

	level, ok := levelStrMap[str]
	if !ok {
		return -1
	}
	return level
}

type LogEntry struct {
	Timestamp string
	Level     string
	Module    string
	Message   string
}
