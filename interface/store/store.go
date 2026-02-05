package store

import (
	"crypto/sha1"
	"time"
)

const ShardCount = 32

// Store 是对外暴露的核心
type Store struct {
	shards        []*shard
	writeCallback func(op string, key string, value []byte, ttl time.Duration)
	stopGC        chan struct{} // 用于停止 GC (优雅退出)
}

// NewStore 构造函数
// 注意：这里不再启动 GC，而是等待 Start() 被调用
func NewStore(writeCb func(string, string, []byte, time.Duration)) *Store {
	s := &Store{
		shards:        make([]*shard, ShardCount),
		writeCallback: writeCb,
		stopGC:        make(chan struct{}),
	}
	for i := 0; i < ShardCount; i++ {
		s.shards[i] = newShard()
	}
	return s
}

// Start 启动后台服务 (GC)
// 必须在 AOF 加载完成后调用
func (s *Store) Start(gcInterval time.Duration) {
	go s.startGC(gcInterval)
}

// Stop 停止后台服务
func (s *Store) Stop() {
	close(s.stopGC)
}

// getShardIndex 计算分片索引
func (s *Store) getShardIndex(key string) int {
	checksum := sha1.Sum([]byte(key))
	return int(checksum[0]) % ShardCount
}

// Set 写入数据
func (s *Store) Set(key string, value []byte, ttl time.Duration) {
	idx := s.getShardIndex(key)
	shard := s.shards[idx]

	shard.Lock()
	defer shard.Unlock()

	exp := int64(0)
	if ttl > 0 {
		exp = time.Now().Add(ttl).UnixNano()
	}

	shard.items[key] = Item{
		Value:      value,
		Expiration: exp,
	}

	// 触发 AOF 写入
	if s.writeCallback != nil {
		s.writeCallback("SET", key, value, ttl)
	}
}

// Get 读取数据
func (s *Store) Get(key string) ([]byte, bool) {
	idx := s.getShardIndex(key)
	shard := s.shards[idx]

	shard.RLock()
	defer shard.RUnlock()

	item, ok := shard.items[key]
	if !ok {
		return nil, false
	}

	// 惰性删除检查
	if item.Expiration > 0 && time.Now().UnixNano() > item.Expiration {
		return nil, false
	}

	return item.Value, true
}

// Delete 删除数据
func (s *Store) Delete(key string) {
	idx := s.getShardIndex(key)
	shard := s.shards[idx]

	shard.Lock()
	defer shard.Unlock()

	delete(shard.items, key)

	// 触发 AOF 删除
	if s.writeCallback != nil {
		s.writeCallback("DELETE", key, nil, 0)
	}
}

// Load 专用于 AOF 恢复数据
// 特点：不会触发 writeCallback，防止死循环
func (s *Store) Load(op string, key string, value []byte, ttl time.Duration) {
	idx := s.getShardIndex(key)
	shard := s.shards[idx]

	shard.Lock()
	defer shard.Unlock()

	if op == "DELETE" {
		delete(shard.items, key)
		return
	}

	exp := int64(0)
	if ttl > 0 {
		exp = time.Now().Add(ttl).UnixNano()
	}
	shard.items[key] = Item{
		Value:      value,
		Expiration: exp,
	}
}
