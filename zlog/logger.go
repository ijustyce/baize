package zlog

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"time"

	"github.com/ijustyce/baize/zlog/lumberjack"
	"github.com/ijustyce/baize/zlog/stime"
	"github.com/rs/zerolog"
)

var mu sync.RWMutex
var loggers = make(map[string]*Logger)
var writers = make(map[string]*bufio.Writer)

var (
	// TimestampFieldName is the field name used for the timestamp field.
	TimestampFieldName = "time"

	// LevelFieldName is the field name used for the level field.
	LevelFieldName = "level"

	// LevelTraceValue is the value used for the trace level field.
	LevelTraceValue = "TRACE"
	// LevelDebugValue is the value used for the debug level field.
	LevelDebugValue = "DEBUG"
	// LevelInfoValue is the value used for the info level field.
	LevelInfoValue = "INFO"
	// LevelWarnValue is the value used for the warn level field.
	LevelWarnValue = "WARN"
	// LevelErrorValue is the value used for the error level field.
	LevelErrorValue = "ERROR"
	// LevelFatalValue is the value used for the fatal level field.
	LevelFatalValue = "FATAL"

	// ErrorStackFieldName is the field name used for error stacks.
	ErrorStackFieldName = "stack"

	LoggerFieldName = "logger"
	TimeFunc        = stime.Now
)

func init() {
	zerolog.TimeFieldFormat = time.DateTime
	zerolog.MessageFieldName = "msg"
	zerolog.LevelFieldName = ""

	startFlusher()
}

// stackFrame 表示调用栈中的一帧，包含文件名、函数名与行号。
type stackFrame struct {
	File     string `json:"file"`
	Function string `json:"function"`
	Line     int    `json:"line"`
}

// captureStack 使用 runtime.Callers 捕获当前调用栈，
// 并提取每一帧的文件名、函数名与行号。
func captureStack(skip int) []stackFrame {
	const maxDepth = 32
	var pcs [maxDepth]uintptr
	// 跳过 captureStack 与 errorMarshal 自身所在的帧。
	n := runtime.Callers(2, pcs[:])
	frames := runtime.CallersFrames(pcs[:n])

	stack := make([]stackFrame, 0, n)
	index := 0
	for {
		index++
		frame, more := frames.Next()
		if skip >= index {
			continue
		}
		stack = append(stack, stackFrame{
			File:     frame.File,
			Function: frame.Function,
			Line:     frame.Line,
		})
		if !more {
			break
		}
	}
	return stack
}

// Config 控制日志滚动行为。
// 未显式设置的字段会回退到默认值（见 DefaultLoggerConfig）。
type Config struct {
	// MaxSize 单个日志文件的最大大小（MB），0 表示不限制。
	MaxSize int
	// MaxBackups 保留的旧日志文件数量，0 表示不限制。
	MaxBackups int
	// MaxAge 保留的旧日志文件的天数，0 表示不限制。
	MaxAge int
	// Compress 是否 gzip 压缩切分后的日志文件。
	Compress bool
	// 日志 root dir
	RootDir string
	// 也写入到 console
	Console   bool
	StackSkip int
}

type Logger struct {
	name      string
	stackSkip int
	logger    zerolog.Logger
}

// NewConfig 返回常用的滚动日志默认配置。
func NewConfig(rootDir string) Config {
	return Config{
		MaxSize:    100,
		MaxBackups: 10,
		MaxAge:     30,
		Compress:   false,
		RootDir:    rootDir,
		StackSkip:  2,
	}
}

// NewLogger 创建（或复用）一个以 name 命名的 logger。
// 每个 logger 写入 rootPath 下的 name.log 文件，并支持滚动与缓冲 I/O。
// 重复使用相同 name 会返回已存在的 logger。
func NewLogger(name string, cfg Config) (*Logger, error) {
	mu.RLock()
	if l, ok := loggers[name]; ok {
		mu.RUnlock()
		return l, nil
	}

	mu.RUnlock()
	mu.Lock()
	defer mu.Unlock()

	logPath := filepath.Join(cfg.RootDir, name+".json")
	writer, ok := writers[logPath]
	if !ok || writer == nil {
		var err error
		writer, err = createWriterLocked(logPath, cfg)
		if err != nil {
			return nil, err
		}
	}

	var finalW io.Writer = writer
	if cfg.Console {
		finalW = io.MultiWriter(writer, os.Stdout)
	}
	logger := &Logger{
		logger:    zerolog.New(finalW),
		name:      name,
		stackSkip: cfg.StackSkip,
	}
	loggers[name] = logger
	return logger, nil
}

func createWriterLocked(logPath string, cfg Config) (*bufio.Writer, error) {
	if cfg.MaxSize == 0 {
		cfg.MaxSize = 100
	}
	if cfg.MaxBackups == 0 {
		cfg.MaxBackups = 10
	}
	if cfg.MaxAge == 0 {
		cfg.MaxAge = 30
	}

	if err := os.MkdirAll(filepath.Dir(logPath), 0755); err != nil {
		return nil, fmt.Errorf("create log dir %q: %w", filepath.Dir(logPath), err)
	}

	lj := &lumberjack.Logger{
		Filename:   logPath,
		MaxSize:    cfg.MaxSize,
		MaxBackups: cfg.MaxBackups,
		MaxAge:     cfg.MaxAge,
		Compress:   cfg.Compress,
	}
	// 使用 bufio 做缓冲 I/O，降低磁盘写入频率。
	writer := bufio.NewWriterSize(lj, 8192)
	writers[logPath] = writer
	return writer, nil
}

func startFlusher() {
	// nolint
	go func() {
		ticker := time.NewTicker(time.Second)
		for range ticker.C {
			Flush()
		}
		ticker.Stop()
	}()
}

// Flush 刷新所有 logger 的缓冲，确保数据写入磁盘。
// 在程序退出前应调用，避免缓冲中的日志丢失。
func Flush() {
	mu.RLock()
	defer mu.RUnlock()
	for _, bw := range writers {
		_ = bw.Flush()
	}
}

func (logger *Logger) Trace() *zerolog.Event {
	return logger.log(LevelTraceValue)
}

func (logger *Logger) Debug() *zerolog.Event {
	return logger.log(LevelDebugValue)
}

func (logger *Logger) Info() *zerolog.Event {
	return logger.log(LevelInfoValue)
}

func (logger *Logger) Warn() *zerolog.Event {
	return logger.log(LevelWarnValue)
}

func (logger *Logger) Error() *zerolog.Event {
	return logger.log(LevelErrorValue)
}

// Fatal 该调用通常很少，没必要复用 log，如果复用，log 函数还需要判断 level
func (logger *Logger) Fatal() *zerolog.Event {
	return logger.logger.Fatal().Time(TimestampFieldName, TimeFunc()).
		Str(LevelFieldName, LevelFatalValue).Str(LoggerFieldName, logger.name)
}

// Panic 该调用通常很少，没必要复用 log，如果复用，log 函数还需要判断 level
func (logger *Logger) Panic() *zerolog.Event {
	return logger.logger.Panic().Time(TimestampFieldName, TimeFunc()).
		Str(LevelFieldName, LevelFatalValue).Str(LoggerFieldName, logger.name)
}

func (logger *Logger) log(level string) *zerolog.Event {
	return logger.logger.Info().Time(TimestampFieldName, TimeFunc()).
		Str(LevelFieldName, level).Str(LoggerFieldName, logger.name)
}

func (logger *Logger) Err(err error) *zerolog.Event {
	return logger.err(err, false)
}

func (logger *Logger) Stack(err error) *zerolog.Event {
	return logger.err(err, true)
}

func (logger *Logger) err(err error, stack bool) *zerolog.Event {
	event := logger.logger.Error().Time(TimestampFieldName, TimeFunc())
	if err != nil {
		event = event.Str(LevelFieldName, LevelErrorValue).Str(LoggerFieldName, logger.name).Err(err)
		if stack {
			return event.Any(ErrorStackFieldName, captureStack(logger.stackSkip))
		}
		return event
	}
	return event.Str(LevelFieldName, LevelInfoValue).Str(LoggerFieldName, logger.name)
}
