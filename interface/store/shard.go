package store

import (
	"sync"
)

// Item 存储实际的数据
type Item struct {
	Value      []byte
	Expiration int64 // 过期时间 (Unix Nano)，0 表示不过期
}

// shard 代表一个分片，拥有独立的锁
type shard struct {
	sync.RWMutex
	items map[string]Item
}

// newShard 创建分片
func newShard() *shard {
	return &shard{
		items: make(map[string]Item),
	}
}
