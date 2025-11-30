package logger

import (
	"context"
	"fmt"
	"io"
	"os"
	"runtime"
	"sync"
	"time"
)

type Level int

const (
	DebugLevel Level = iota
	InfoLevel
	WarnLevel
	ErrorLevel
	FatalLevel
)

func (l Level) String() string {
	switch l {
	case DebugLevel:
		return "DEBUG"
	case InfoLevel:
		return "INFO"
	case WarnLevel:
		return "WARN"
	case ErrorLevel:
		return "ERROR"
	case FatalLevel:
		return "FATAL"
	default:
		return "UNKNOWN"
	}
}

func ParseLevel(s string) Level {
	switch s {
	case "debug":
		return DebugLevel
	case "info":
		return InfoLevel
	case "warn", "warning":
		return WarnLevel
	case "error":
		return ErrorLevel
	case "fatal":
		return FatalLevel
	default:
		return InfoLevel
	}
}

type Fields map[string]interface{}

type Logger struct {
	output      io.Writer
	minLevel    Level
	mu          sync.Mutex
	fields      Fields
	ctx         context.Context
	enableColor bool
	enableJSON  bool
}

type Config struct {
	Output      io.Writer
	MinLevel    Level
	EnableColor bool
	EnableJSON  bool
}

func New(cfg Config) *Logger {
	if cfg.Output == nil {
		cfg.Output = os.Stdout
	}

	return &Logger{
		output:      cfg.Output,
		minLevel:    cfg.MinLevel,
		fields:      make(Fields),
		enableColor: cfg.EnableColor,
		enableJSON:  cfg.EnableJSON,
	}
}

var (
	defaultLogger *Logger
	once          sync.Once
)

func InitDefault(cfg Config) {
	once.Do(func() {
		defaultLogger = New(cfg)
	})
}

func GetDefault() *Logger {
	if defaultLogger == nil {
		defaultLogger = New(Config{
			Output:      os.Stdout,
			MinLevel:    InfoLevel,
			EnableColor: true,
			EnableJSON:  false,
		})
	}
	return defaultLogger
}

func (l *Logger) log(level Level, msg string, fields ...Fields) {
	if level < l.minLevel {
		return
	}

	l.mu.Lock()
	defer l.mu.Unlock()

	entry := logEntry{
		Timestamp: time.Now(),
		Level:     level,
		Message:   msg,
		Fields:    l.mergeFields(fields...),
		File:      l.getCaller(),
	}

	var output string
	if l.enableJSON {
		output = entry.toJSON()
	} else {
		output = entry.toString(l.enableColor)
	}

	fmt.Fprintln(l.output, output)

	if level == FatalLevel {
		os.Exit(1)
	}
}

func (l *Logger) mergeFields(fields ...Fields) Fields {
	merged := make(Fields)

	for k, v := range l.fields {
		merged[k] = v
	}

	for _, f := range fields {
		for k, v := range f {
			merged[k] = v
		}
	}

	return merged
}

func (l *Logger) getCaller() string {
	_, file, line, ok := runtime.Caller(3)
	if !ok {
		return "unknown:0"
	}

	for i := len(file) - 1; i > 0; i-- {
		if file[i] == '/' || file[i] == '\\' {
			file = file[i+1:]
			break
		}
	}
	return fmt.Sprintf("%s:%d", file, line)
}

func (l *Logger) Debug(msg string, fields ...Fields) {
	l.log(DebugLevel, msg, fields...)
}

func (l *Logger) Info(msg string, fields ...Fields) {
	l.log(InfoLevel, msg, fields...)
}

func (l *Logger) Warn(msg string, fields ...Fields) {
	l.log(WarnLevel, msg, fields...)
}

func (l *Logger) Error(msg string, fields ...Fields) {
	l.log(ErrorLevel, msg, fields...)
}

func (l *Logger) Fatal(msg string, fields ...Fields) {
	l.log(FatalLevel, msg, fields...)
}
func (l *Logger) WithContext(ctx context.Context) *Logger {
	return &Logger{
		output:      l.output,
		minLevel:    l.minLevel,
		fields:      l.copyFields(),
		ctx:         ctx,
		enableColor: l.enableColor,
		enableJSON:  l.enableJSON,
	}
}

func (l *Logger) WithFields(fields Fields) *Logger {
	newFields := l.copyFields()
	for k, v := range fields {
		newFields[k] = v
	}
	return &Logger{
		output:      l.output,
		minLevel:    l.minLevel,
		fields:      newFields,
		ctx:         l.ctx,
		enableColor: l.enableColor,
		enableJSON:  l.enableJSON,
	}
}

func (l *Logger) copyFields() Fields {
	copied := make(Fields, len(l.fields))
	for k, v := range l.fields {
		copied[k] = v
	}
	return copied
}

func Debug(msg string, fields ...Fields) {
	GetDefault().Debug(msg, fields...)
}

func Info(msg string, fields ...Fields) {
	GetDefault().Info(msg, fields...)
}

func Warn(msg string, fields ...Fields) {
	GetDefault().Warn(msg, fields...)
}

func Error(msg string, fields ...Fields) {
	GetDefault().Error(msg, fields...)
}

func Fatal(msg string, fields ...Fields) {
	GetDefault().Fatal(msg, fields...)
}

func WithFields(fields Fields) *Logger {
	return GetDefault().WithFields(fields)
}

func WithContext(ctx context.Context) *Logger {
	return GetDefault().WithContext(ctx)
}
