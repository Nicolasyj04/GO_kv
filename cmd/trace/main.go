package main

import (
	"fmt"
	"os"
	"runtime/trace" // 核心包
	"sync"
	"time"
)

func main() {
	// 1. 创建 trace 文件
	f, err := os.Create("trace.out")
	if err != nil {
		panic(err)
	}
	defer f.Close()

	// 2. 启动 trace 采集
	// 参数说明：trace.Start 接收一个 io.Writer，会将所有的追踪数据写入该文件。
	if err := trace.Start(f); err != nil {
		panic(err)
	}
	// 必须调用 Stop，否则数据可能不会完整刷新到磁盘
	defer trace.Stop()

	// --- 以下是我们要观察的业务逻辑 ---
	// var wg sync.WaitGroup
	// for i := 0; i < 5; i++ {
	// 	wg.Add(1)
	// 	go func(id int) {
	// 		defer wg.Done()
	// 		worker(id)
	// 	}(i)
	// }
	// wg.Wait()
	// fmt.Println("任务完成，trace 数据已生成。")

	// --- 以下是我们要观察的业务逻辑1 ---
	channelBlocking()
	fmt.Println("任务完成，trace 数据已生成。")
}

func worker(id int) {
	// 模拟一些工作负载
	sum := 0
	for i := 0; i < 1000000; i++ {
		sum += i
	}
	fmt.Printf("Worker %d finished\n", id)
}
func channelBlocking() {
	ch := make(chan int) // 无缓冲
	var wg sync.WaitGroup

	// 启动 50 个发送者
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 1000; j++ {
				ch <- j // 阻塞在这里，直到有人取走
			}
		}()
	}

	// 启动 1 个慢速接收者
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 50000; i++ {
			<-ch
			time.Sleep(1 * time.Microsecond) // 模拟处理耗时
		}
	}()
	wg.Wait()
}
