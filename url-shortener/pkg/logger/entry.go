package logger

import (
	"fmt"
	"strings"
	"time"

	jsoniter "github.com/json-iterator/go"
)

type logEntry struct {
	Timestamp time.Time
	Level     Level
	Message   string
	Fields    Fields
	File      string
}

// ANSI color codes
const (
	colorReset  = "\033[0m"
	colorRed    = "\033[31m"
	colorYellow = "\033[33m"
	colorBlue   = "\033[34m"
	colorGray   = "\033[90m"
	colorCyan   = "\033[36m"
	colorWhite  = "\033[37m"
)

func (e *logEntry) toString(enableColor bool) string {
	var b strings.Builder

	timeStamp := e.Timestamp.Format("2006-01-02 15:04:05")
	if enableColor {
		b.WriteString(colorGray)
	}
	b.WriteString(timeStamp)
	if enableColor {
		b.WriteString(colorReset)
	}
	b.WriteString(" ")

	levelStr := fmt.Sprintf("[%-5s]", e.Level.String())
	if enableColor {
		b.WriteString(e.getLevelColor())
	}
	b.WriteString(levelStr)
	if enableColor {
		b.WriteString(colorReset)
	}
	b.WriteString(" ")

	if enableColor {
		b.WriteString(colorCyan)
	}
	b.WriteString(fmt.Sprintf("%-20s", e.File))
	if enableColor {
		b.WriteString(colorReset)
	}
	b.WriteString(" ")

	b.WriteString(e.Message)

	if len(e.Fields) > 0 {
		b.WriteString(" ")
		if enableColor {
			b.WriteString(colorGray)
		}
		var fieldParts []string
		for k, v := range e.Fields {
			fieldParts = append(fieldParts, fmt.Sprintf("%s=%v", k, v))
		}
		b.WriteString(strings.Join(fieldParts, " "))
		if enableColor {
			b.WriteString(colorReset)
		}
	}

	return b.String()
}

func (e *logEntry) toJSON() string {
	data := map[string]interface{}{
		"timestamp": e.Timestamp.Format(time.RFC3339),
		"level":     e.Level.String(),
		"message":   e.Message,
		"file":      e.File,
	}

	for k, v := range e.Fields {
		data[k] = v
	}

	jsonStr, _ := jsoniter.MarshalToString(data)

	return jsonStr
}

func (e *logEntry) getLevelColor() string {
	switch e.Level {
	case DebugLevel:
		return colorBlue
	case InfoLevel:
		return colorCyan
	case WarnLevel:
		return colorYellow
	case ErrorLevel, FatalLevel:
		return colorRed
	default:
		return colorReset
	}
}
