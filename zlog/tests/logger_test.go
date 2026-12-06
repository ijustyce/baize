package tests

import (
	"errors"
	"io"
	"os"
	"testing"

	"github.com/ijustyce/baize/zlog"
	"github.com/rs/zerolog"
)

func TestLogger(t *testing.T) {
	// 我们创建 logger 的姿势，内置修复版 lumberjack 并用 bufio
	defer zlog.Flush()
	config := zlog.NewConfig("/tmp/zlog")
	// 同时打印到控台的开关，默认关
	config.Console = true
	appLogger, err := zlog.NewLogger("app", config)
	if err != nil {
		t.Fatal(err)
	}

	// 除了新增 Stack 外，实际使用时 api 完全兼容
	appLogger.Trace().Str("key", "value").Msg("trace")
	appLogger.Debug().Str("key", "value").Msg("debug")
	appLogger.Info().Str("key", "value").Msg("info")
	appLogger.Warn().Str("key", "value").Msg("warn")
	appLogger.Error().Str("key", "value").Msg("error")
	appLogger.Err(errors.New("this is a error")).Str("key", "value").Msg("error2")
	// appLogger.Err() 的增强版本，同时打印堆栈，无需使用 pkgerrors
	appLogger.Stack(errors.New("this is a error")).Str("key", "value").Msg("error with stack")
}

func TestZeroLogger(t *testing.T) {
	// 官方创建 logger 姿势，无滚动能力，同步写
	file, err := os.Open("/tmp/zlog/zerolog.json")
	if err != nil {
		t.Fatal(err)
	}
	w := io.MultiWriter(os.Stdout, file)
	appLogger := zerolog.New(w).With().Timestamp().Logger()

	appLogger.Trace().Str("key", "value").Msg("trace")
	appLogger.Debug().Str("key", "value").Msg("debug")
	appLogger.Info().Str("key", "value").Msg("info")
	appLogger.Warn().Str("key", "value").Msg("warn")
	appLogger.Error().Str("key", "value").Msg("error")
	appLogger.Err(errors.New("this is a error")).Str("key", "value").Msg("error2")
}
