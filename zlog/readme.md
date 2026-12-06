# zlog

## 说明
基于 [zerolog](https://github.com/rs/zerolog) 但稍作增强：  
1. 内置修复版 [lumberjack](https://github.com/ijustyce/baize/blob/main/zlog/lumberjack/readme.md)
2. 在不损失性能的前提下，将时间字段先打印，然后是 level 字段；
3. 支持 logger 字段；
4. 内置 stack 能力；
5. 若日志路径一致，则底层 writer 复用，且直接用 bio 并定时每5秒刷写一次；
6. 内置且默认用 stime，性能比 time 更高，但休眠期间时间会暂停，仅适合服务器环境；

## 简单使用
```go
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
```
作为对比，官方原版的使用姿势为：  
```go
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
```

最后，我们对比下日志输出，我们输出如下：
```shell
{"time":"2026-12-06 20:29:14","level":"TRACE","logger":"app","key":"value","msg":"trace"}
{"time":"2026-12-06 20:29:14","level":"DEBUG","logger":"app","key":"value","msg":"debug"}
{"time":"2026-12-06 20:29:14","level":"INFO","logger":"app","key":"value","msg":"info"}
{"time":"2026-12-06 20:29:14","level":"WARN","logger":"app","key":"value","msg":"warn"}
{"time":"2026-12-06 20:29:14","level":"ERROR","logger":"app","key":"value","msg":"error"}
{"time":"2026-12-06 20:29:14","level":"ERROR","logger":"app","error":"this is a error","key":"value","msg":"error2"}
{"time":"2026-12-06 20:29:14","level":"ERROR","logger":"app","error":"this is a error","stack":[{"file":"/data/code/golang/baize/zlog/logger_test.go","function":"github.com/ijustyce/baize/zlog.TestLogger","line":23},{"file":"/home/deepin/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.26.11.linux-amd64/src/testing/testing.go","function":"testing.tRunner","line":2036},{"file":"/home/deepin/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.26.11.linux-amd64/src/runtime/asm_amd64.s","function":"runtime.goexit","line":1771}],"key":"value","msg":"error with stack"}
```
官方版本的输出如下：
```shell
{"key":"value","time":"2026-12-06 20:35:35","msg":"trace"}
{"key":"value","time":"2026-12-06 20:35:35","msg":"debug"}
{"key":"value","time":"2026-12-06 20:35:35","msg":"info"}
{"key":"value","time":"2026-12-06 20:35:35","msg":"warn"}
{"key":"value","time":"2026-12-06 20:35:35","msg":"error"}
{"error":"this is a error","key":"value","time":"2026-12-06 20:35:35","msg":"error2"}
```

## 为何执着于 time 字段在最前面
log 的生命周期中，打印只是出生，后续还有采集，而采集时，通常以前面4KB或更大为指纹，若时间在后，指纹则可能重复，最终导致日志采集混乱。  
这是我们线上真实遇到的场景，除了该场景，还有滚动时的空洞问题，这也是为什么内置一个修复版本的 lumberjack 而不是直接依赖它。