package main

import (
	"os"
	"runtime"
	"runtime/trace"
	"sync"
)

func main() {
	f, _ := os.Create("gc_trace.out")
	defer f.Close()
	trace.Start(f)
	defer trace.Stop()

	// 限制 P 的数量，更容易观察到调度干扰
	runtime.GOMAXPROCS(2)

	var wg sync.WaitGroup
	// 启动多个协程疯狂分配内存
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 500; j++ {
				// 每次循环分配 1MB 内存并立即丢弃
				_ = make([]byte, 1024*1024)
			}
		}()
	}
	wg.Wait()
}
