package stime

import (
	"time"
	_ "unsafe" // required to use //go:linkname
)

// stime linux 单调时钟，休眠后会停止时钟，唤醒后继续，如有休眠，时间将不准确
// 性能比 time.Now 要高 3 倍，适用于测量的场景，不适用于报时场景
// pod 中可无脑使用 stime，本地开发时，谨慎使用！

//go:noescape
//go:linkname nanotime runtime.nanotime
func nanotime() int64

var diff int64

func init() {
	diff = time.Now().UnixMilli() - (nanotime() / 1e6)
}

func UnixMilli() int64 {
	return (nanotime() / 1e6) + diff
}

func Now() time.Time {
	return time.UnixMilli(UnixMilli())
}
