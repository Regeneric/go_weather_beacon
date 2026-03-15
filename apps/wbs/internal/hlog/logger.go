package hlog

import "strings"

type LogLevel uint8

const (
	RFU2    LogLevel = 255
	TRACE   LogLevel = 200
	DEBUG   LogLevel = 100
	INFO    LogLevel = 20
	WARN    LogLevel = 10
	ERROR   LogLevel = 5
	DISABLE LogLevel = 1
	RFU1    LogLevel = 0
)

type SerialLog struct {
	LogLevel LogLevel
}

func ToLevel(l string) (LogLevel, bool) {
	l = strings.ToUpper(l)
	logLevel := map[string]LogLevel{
		"TRACE":   TRACE,
		"DEBUG":   DEBUG,
		"INFO":    INFO,
		"WARN":    WARN,
		"ERROR":   ERROR,
		"DISABLE": DISABLE,
	}

	level, ok := logLevel[l]
	if !ok {
		level = DEBUG
	}
	return level, ok
}

func kvPrint(kv ...any) {
	for i := 0; i+1 < len(kv); i += 2 {
		if i%2 != 0 {
			break // Drop last key if the len(kv) is odd
		}

		print(" ")
		print(kv[i])
		print("=")
		print(kv[i+1])
	}
}

func (s *SerialLog) With(kv ...any) *SerialLog { return s } // TODO

func (s *SerialLog) Debug(msg string, kv ...any) {
	if s.LogLevel >= DEBUG {
		print("[DBG] " + msg)
		kvPrint(kv...)
		print("\r\n")
	}
}

func (s *SerialLog) Info(msg string, kv ...any) {
	if s.LogLevel >= INFO {
		print("[INF] " + msg)
		kvPrint(kv...)
		print("\r\n")
	}
}

func (s *SerialLog) Warn(msg string, kv ...any) {
	if s.LogLevel >= WARN {
		print("[WRN] " + msg)
		kvPrint(kv...)
		print("\r\n")
	}
}

func (s *SerialLog) Error(msg string, kv ...any) {
	if s.LogLevel >= ERROR {
		print("[ERR] " + msg)
		kvPrint(kv...)
		print("\r\n")
	}
}
