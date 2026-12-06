package stime

import (
	"log"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func BenchmarkTime1(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = time.Now().UnixMilli()
	}
}

// go test ./stime -bench=Time2 -run=^a -test.benchmem -benchtime=300000x
// 41.37ns  41.05ns  37.77
func BenchmarkTime2(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = Now()
	}
}

// go test ./stime -bench=Time3 -run=^a -test.benchmem -benchtime=300000x
// 80.76ns	77.55ns  80.06
func BenchmarkTime3(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = time.Now()
	}
}

func BenchmarkTime4(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = Now()
	}
}

func TestNow(t *testing.T) {
	for i := 0; i < 100; i++ {
		now := time.Now()
		sNow := Now()

		nowStr := now.Format(time.DateTime)
		sNowStr := sNow.Format(time.DateTime)

		assert.Equal(t, nowStr, sNowStr)
		log.Default().Printf("test passed now %s sNow %s", nowStr, sNowStr)
	}
}
