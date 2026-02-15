package main

import (
	"os"
	"runtime"
	"runtime/trace"
	"sync"
)

// 1. 定义对象池
var bytePool = sync.Pool{
	// New 函数定义了当池子里没东西时，该如何创建一个新对象
	New: func() interface{} {
		// 每次分配 1MB
		b := make([]byte, 1024*1024)
		return &b // 存储指针以减少逃逸开销
	},
}

func main() {
	f, _ := os.Create("pool_trace.out")
	defer f.Close()
	trace.Start(f)
	defer trace.Stop()

	runtime.GOMAXPROCS(2)

	var wg sync.WaitGroup
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 500; j++ {
				// 2. 从池中获取内存，而不是直接 make
				obj := bytePool.Get().(*[]byte)

				// 模拟业务逻辑：使用这块内存
				(*obj)[0] = 1

				// 3. 重要：使用完后放回池中供他人复用
				bytePool.Put(obj)
			}
		}()
	}
	wg.Wait()
}
