package zap

type Field struct {
	Key   string
	Value any
}

func String(key, value string) Field {
	return Field{Key: key, Value: value}
}
func Int(key string, value int) Field {
	return Field{Key: key, Value: value}
}
