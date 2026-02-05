package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"GO_learn/interface/aof"
	"GO_learn/interface/httpserver"
	"GO_learn/interface/store"
)

func main() {
	// 1. 初始化 AOF
	aofHandler, err := aof.NewAOF("database.aof")
	if err != nil {
		log.Fatal(err)
	}
	defer aofHandler.Close()

	// 2. 初始化 Store (注入 AOF 写入逻辑)
	// 此时 Store 尚未启动 GC，处于静止状态
	kv := store.NewStore(func(op string, k string, v []byte, ttl time.Duration) {
		aofHandler.Write(op, k, v, ttl)
	})

	// 3. AOF 重放 (数据恢复)
	// 使用 Load 方法，只更新内存，不写文件
	fmt.Println("Recovering data from disk...")
	err = aofHandler.Read(func(op string, k string, v []byte, ttl time.Duration) {
		kv.Load(op, k, v, ttl)
	})
	if err != nil {
		log.Printf("Warning: AOF read error: %v", err)
	}

	// 4. 数据恢复完毕，正式启动 Store (开启后台 GC)
	// 此时若 GC 发现过期数据，会触发回调写入 DELETE 到 AOF
	kv.Start(1 * time.Second)
	defer kv.Stop() // 虽然 main 退出时程序就挂了，但保持好习惯

	// 5. 初始化 HTTP Server
	server := httpserver.NewServer(kv)

	mux := http.NewServeMux()
	server.RegisterRoutes(mux)

	// 6. 启动服务
	fmt.Println("KV Store is running on :8080")
	// 监听所有网卡
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}
}
